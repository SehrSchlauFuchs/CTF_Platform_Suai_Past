package orchestrator

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"backend/internal/database"
	"backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// GORM models for direct CTFd DB updates
type CtfdTeam struct {
	ID        uint   `gorm:"primaryKey;column:id"`
	Name      string `gorm:"column:name;unique"`
	Email     string `gorm:"column:email"`
	Password  string `gorm:"column:password"`
	CaptainID *uint  `gorm:"column:captain_id"`
	Hidden    bool   `gorm:"column:hidden;default:false"`
	Banned    bool   `gorm:"column:banned;default:false"`
}

func (CtfdTeam) TableName() string {
	return "teams"
}

type CtfdUser struct {
	ID       uint   `gorm:"primaryKey;column:id"`
	Name     string `gorm:"column:name;unique"`
	Email    string `gorm:"column:email;unique"`
	Password string `gorm:"column:password"`
	Type     string `gorm:"column:type"` // "user" or "admin"
	TeamID   *uint  `gorm:"column:team_id"`
	Verified bool   `gorm:"column:verified;default:true"`
	Hidden   bool   `gorm:"column:hidden;default:false"`
	Banned   bool   `gorm:"column:banned;default:false"`
}

func (CtfdUser) TableName() string {
	return "users"
}

// Helpers
func execDockerCmd(args ...string) (string, error) {
	cmd := exec.Command("docker", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("docker command failed: %w (stderr: %s)", err, stderr.String())
	}
	return strings.TrimSpace(stdout.String()), nil
}

// GetEventDSN parses main database URL and changes database name to ctfd_event_<ID>
func GetEventDSN(eventID uint) string {
	mainDSN := os.Getenv("DATABASE_URL")
	if mainDSN == "" {
		mainDSN = "host=localhost user=suai_ctf_user password=suai_ctf_password dbname=suai_ctf_db port=5432 sslmode=disable"
	}
	dbName := fmt.Sprintf("ctfd_event_%d", eventID)

	if strings.HasPrefix(mainDSN, "postgresql://") || strings.HasPrefix(mainDSN, "postgres://") {
		idx := strings.LastIndex(mainDSN, "/")
		if idx != -1 {
			qIdx := strings.Index(mainDSN[idx:], "?")
			if qIdx != -1 {
				return mainDSN[:idx] + "/" + dbName + mainDSN[idx+qIdx:]
			}
			return mainDSN[:idx] + "/" + dbName
		}
	}

	if strings.Contains(mainDSN, "dbname=") {
		re := regexp.MustCompile(`dbname=[^\s]+`)
		return re.ReplaceAllString(mainDSN, "dbname="+dbName)
	}

	return mainDSN
}

func createDatabaseIfNotExist(dbName string) error {
	var exists bool
	err := database.DB.Raw("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = ?)", dbName).Scan(&exists).Error
	if err != nil {
		return fmt.Errorf("failed to check database existence: %w", err)
	}

	if !exists {
		err = database.DB.Exec(fmt.Sprintf("CREATE DATABASE %s", dbName)).Error
		if err != nil {
			return fmt.Errorf("failed to create database %s: %w", dbName, err)
		}
		log.Printf("[Orchestrator] Created Postgres database: %s", dbName)
	}
	return nil
}

// SetupCTFdInstance automatically initializes the CTFd setup page
func SetupCTFdInstance(containerName string, eventName string, mode models.EventMode) error {
	baseURL := fmt.Sprintf("http://%s:8000", containerName)
	log.Printf("[Orchestrator] Starting auto-setup for %s at %s", containerName, baseURL)

	jar, err := cookiejar.New(nil)
	if err != nil {
		return err
	}
	client := &http.Client{
		Timeout: 20 * time.Second,
		Jar:     jar,
	}

	// 1. Wait for reachable
	var resp *http.Response
	for i := 0; i < 30; i++ {
		resp, err = client.Get(baseURL + "/setup")
		if err == nil && resp.StatusCode == 200 {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil || resp == nil || resp.StatusCode != 200 {
		return fmt.Errorf("CTFd container %s is unreachable or failed to start migrations", containerName)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return err
	}

	htmlContent := string(bodyBytes)
	nonce := extractNonce(htmlContent)
	if nonce == "" {
		log.Printf("[Orchestrator] Setup nonce not found; setup might be completed already.")
		return nil
	}

	// 2. Perform POST to /setup
	userMode := "teams"
	if mode == models.EventModeSolo {
		userMode = "users"
	}

	formData := url.Values{
		"ctf_name":                {eventName},
		"ctf_description":         {"Автоматически развернутая CTF-платформа"},
		"user_mode":               {userMode},
		"challenge_visibility":    {"private"},
		"account_visibility":      {"public"},
		"score_visibility":        {"public"},
		"registration_visibility": {"public"},
		"verify_emails":           {"false"},
		"team_size":               {"10"},
		"name":                    {"admin"},
		"email":                   {"admin@ctf.local"},
		"password":                {"admin"},
		"ctf_theme":               {"core"},
		"social_shares":           {"true"},
		"_submit":                 {"Finish"},
		"nonce":                   {nonce},
	}

	req, err := http.NewRequest("POST", baseURL+"/setup", strings.NewReader(formData.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", baseURL+"/setup")

	resp, err = client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to submit CTFd setup form: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 && resp.StatusCode != 302 {
		return fmt.Errorf("CTFd setup returned non-OK status: %d", resp.StatusCode)
	}

	log.Printf("[Orchestrator] Auto-setup completed successfully for %s", containerName)
	return nil
}

func extractNonce(html string) string {
	re1 := regexp.MustCompile(`<input[^>]*id="nonce"[^>]*value="([^"]+)"`)
	if match := re1.FindStringSubmatch(html); len(match) > 1 {
		return match[1]
	}
	re2 := regexp.MustCompile(`'csrfNonce'\s*:\s*"([^"]+)"`)
	if match := re2.FindStringSubmatch(html); len(match) > 1 {
		return match[1]
	}
	re3 := regexp.MustCompile(`"csrfNonce"\s*:\s*"([^"]+)"`)
	if match := re3.FindStringSubmatch(html); len(match) > 1 {
		return match[1]
	}
	return ""
}

// GetDockerNetwork dynamically finds the active network for event containers
func GetDockerNetwork() string {
	envNet := os.Getenv("DOCKER_NETWORK")
	if envNet != "" {
		return envNet
	}
	// List networks and search for one matching ctfguap or cyberpoligon
	out, err := execDockerCmd("network", "ls", "--format", "{{.Name}}")
	if err == nil {
		lines := strings.Split(out, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.Contains(line, "ctfguap") || strings.Contains(line, "cyberpoligon") {
				return line
			}
		}
	}
	return "bridge"
}

// StartCtfdContainer provisions Postgres database & starts docker container
func StartCtfdContainer(event *models.Event) error {
	// Ensure port and mode are set (in case of seeded data)
	if event.Port == 0 {
		var maxPort uint
		database.DB.Model(&models.Event{}).Select("COALESCE(MAX(port), 0)").Scan(&maxPort)
		if maxPort < 8000 {
			maxPort = 8000
		}
		event.Port = int(maxPort + 1)
		database.DB.Save(event)
	}
	if event.Mode == "" {
		event.Mode = models.EventModeTeam
		database.DB.Save(event)
	}

	dbName := fmt.Sprintf("ctfd_event_%d", event.ID)
	containerName := fmt.Sprintf("ctfd-event-%d", event.ID)

	// 1. Create database
	err := createDatabaseIfNotExist(dbName)
	if err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}

	// 2. Stop/remove if already exists
	_, _ = execDockerCmd("stop", containerName)
	_, _ = execDockerCmd("rm", containerName)

	// 3. Start container on dynamically detected network
	portMapping := fmt.Sprintf("%d:8000", event.Port)
	dbURL := fmt.Sprintf("postgresql+psycopg2://suai_ctf_user:suai_ctf_password@postgres:5432/%s", dbName)
	dockerNetwork := GetDockerNetwork()

	log.Printf("[Orchestrator] Starting CTFd container %s on port %d using network %s...", containerName, event.Port, dockerNetwork)
	containerID, err := execDockerCmd("run", "-d",
		"--name", containerName,
		"--network", dockerNetwork,
		"-p", portMapping,
		"-e", "DATABASE_URL="+dbURL,
		"-e", "SECRET_KEY=SecretKeyForEvent"+strconv.Itoa(int(event.ID)),
		"-e", "UPLOAD_FOLDER=/var/uploads",
		"ctfd-mixed:latest",
	)
	if err != nil {
		return fmt.Errorf("failed to run CTFd container: %w", err)
	}

	event.ContainerID = containerID
	database.DB.Save(event)
	log.Printf("[Orchestrator] CTFd container started with ID: %s", containerID)

	// 4. Perform auto-setup in background
	go func() {
		err := SetupCTFdInstance(containerName, event.Name, event.Mode)
		if err != nil {
			log.Printf("[Orchestrator] Error during CTFd auto-setup: %v", err)
		} else {
			// Sync any already registered users/teams after setup
			SyncAllRegisteredParticipants(event.ID)
		}
	}()

	return nil
}

// SyncParticipant connects to the CTFd DB and synchronizes team and user info
func SyncParticipant(eventID uint, user *models.User, team *models.EventTeam) error {
	dsn := GetEventDSN(eventID)
	// Open connection to event DB
	eventDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to event database: %w", err)
	}

	var ctfdTeamID *uint = nil

	// Sync Team first (if it's a team event or if team info is present)
	if team != nil {
		var cTeam CtfdTeam
		err = eventDB.Where("name = ?", team.Teamname).First(&cTeam).Error
		if err != nil {
			if gorm.ErrRecordNotFound == err {
				cTeam = CtfdTeam{
					Name:     team.Teamname,
					Email:    team.Teamname + "@ctf.local",
					Password: team.InviteCode,
				}
				if err = eventDB.Create(&cTeam).Error; err != nil {
					return fmt.Errorf("failed to create team in CTFd: %w", err)
				}
				log.Printf("[Orchestrator] Synced team %s to CTFd", team.Teamname)
			} else {
				return err
			}
		}
		ctfdTeamID = &cTeam.ID
	}

	// Sync User
	var cUser CtfdUser
	err = eventDB.Where("email = ?", user.Email).First(&cUser).Error
	if err != nil {
		if gorm.ErrRecordNotFound == err {
			cUser = CtfdUser{
				Name:     user.Nickname,
				Email:    user.Email,
				Password: user.PasswordHash, // copy main platform bcrypt hash
				Type:     "user",
				TeamID:   ctfdTeamID,
				Verified: true,
			}
			if err = eventDB.Create(&cUser).Error; err != nil {
				return fmt.Errorf("failed to create user in CTFd: %w", err)
			}
			log.Printf("[Orchestrator] Synced user %s to CTFd", user.Nickname)
		} else {
			return err
		}
	} else {
		// Update team association if changed
		cUser.TeamID = ctfdTeamID
		eventDB.Save(&cUser)
	}

	// Set Captain if team is present and has no captain
	if team != nil {
		var cTeam CtfdTeam
		if err = eventDB.First(&cTeam, *ctfdTeamID).Error; err == nil && cTeam.CaptainID == nil {
			cTeam.CaptainID = &cUser.ID
			eventDB.Save(&cTeam)
			log.Printf("[Orchestrator] Appointed user %s as captain of team %s", cUser.Name, cTeam.Name)
		}
	}

	return nil
}

// SyncAllRegisteredParticipants fetches all registrations from main DB and syncs them to event CTFd
func SyncAllRegisteredParticipants(eventID uint) {
	log.Printf("[Orchestrator] Beginning batch synchronization for event #%d...", eventID)
	var eventTeams []models.EventTeam
	if err := database.DB.Where("event_id = ?", eventID).Find(&eventTeams).Error; err != nil {
		log.Printf("[Orchestrator] Batch sync error: %v", err)
		return
	}

	for _, et := range eventTeams {
		// Get all members of the team
		var memberIDs []uint
		database.DB.Table("event_team_members").Where("event_team_id = ?", et.ID).Pluck("user_id", &memberIDs)

		for _, uid := range memberIDs {
			var u models.User
			if err := database.DB.First(&u, uid).Error; err == nil {
				_ = SyncParticipant(eventID, &u, &et)
			}
		}
	}
	log.Printf("[Orchestrator] Batch synchronization complete for event #%d.", eventID)
}

// IsContainerRunning checks if the given docker container is currently running
func IsContainerRunning(containerName string) bool {
	status, err := execDockerCmd("inspect", "-f", "{{.State.Running}}", containerName)
	if err != nil {
		return false
	}
	return status == "true"
}

// RecoverActiveContainers ensures all active or scheduled events have running containers on backend start
func RecoverActiveContainers() {
	log.Printf("[Orchestrator] Running self-healing/container recovery check...")
	var activeEvents []models.Event
	err := database.DB.Where("status = ? OR status = ?", models.EventStatusScheduled, models.EventStatusActive).Find(&activeEvents).Error
	if err != nil {
		log.Printf("[Orchestrator] Failed to fetch active/scheduled events: %v", err)
		return
	}

	for _, event := range activeEvents {
		containerName := fmt.Sprintf("ctfd-event-%d", event.ID)
		if !IsContainerRunning(containerName) {
			log.Printf("[Orchestrator] Event #%d (%s) container is not running. Starting...", event.ID, event.Name)
			go func(e models.Event) {
				if err := StartCtfdContainer(&e); err != nil {
					log.Printf("[Orchestrator] Recovery error for event #%d: %v", e.ID, err)
				}
			}(event)
		} else {
			log.Printf("[Orchestrator] Event #%d (%s) container is already running.", event.ID, event.Name)
			if event.Port == 0 {
				out, err := execDockerCmd("inspect", "-f", `{{range $p, $conf := .NetworkSettings.Ports}}{{if eq $p "8000/tcp"}}{{(index $conf 0).HostPort}}{{end}}{{end}}`, containerName)
				if err == nil && out != "" {
					if portInt, err := strconv.Atoi(strings.TrimSpace(out)); err == nil && portInt > 0 {
						event.Port = portInt
						database.DB.Save(&event)
						log.Printf("[Orchestrator] Recovered port %d for event #%d", portInt, event.ID)
					}
				}
			}
		}
	}
}
