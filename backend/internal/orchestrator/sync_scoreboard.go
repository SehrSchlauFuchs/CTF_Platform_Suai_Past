package orchestrator

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	"backend/internal/database"
	"backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// getEventDB connects to the database of the specified event
func getEventDB(eventID uint) (*gorm.DB, error) {
	mainDSN := os.Getenv("DATABASE_URL")
	if mainDSN == "" {
		mainDSN = "host=postgres user=suai_ctf_user password=suai_ctf_password dbname=suai_ctf_db port=5432 sslmode=disable"
	}
	dbName := fmt.Sprintf("ctfd_event_%d", eventID)

	var eventDSN string
	if strings.HasPrefix(mainDSN, "postgres://") || strings.HasPrefix(mainDSN, "postgresql://") {
		u, err := url.Parse(mainDSN)
		if err != nil {
			return nil, err
		}
		u.Path = "/" + dbName
		eventDSN = u.String()
	} else {
		// Key-value format
		parts := strings.Fields(mainDSN)
		dbNameSet := false
		for i, part := range parts {
			if strings.HasPrefix(part, "dbname=") {
				parts[i] = "dbname=" + dbName
				dbNameSet = true
			}
		}
		if !dbNameSet {
			parts = append(parts, "dbname="+dbName)
		}
		eventDSN = strings.Join(parts, " ")
	}

	return gorm.Open(postgres.Open(eventDSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
}

type CTFdUserScore struct {
	Email       string
	SolveScore  int
	AwardScore  int
	SolvesCount int
}

// SyncAllEventsScoreboard aggregates user scores across all active and completed events
func SyncAllEventsScoreboard() {
	log.Println("[ScoreboardSync] Starting global scoreboard synchronization...")

	// 1. Fetch all active and completed events
	var events []models.Event
	err := database.DB.Where("status IN ?", []models.EventStatus{models.EventStatusActive, models.EventStatusCompleted}).Find(&events).Error
	if err != nil {
		log.Printf("[ScoreboardSync] Error fetching events: %v", err)
		return
	}

	// Keep track of stats per user email
	userScores := make(map[string]int)
	userSolves := make(map[string]int)
	userCompete := make(map[string]int)

	for _, event := range events {
		eventDB, err := getEventDB(event.ID)
		if err != nil {
			log.Printf("[ScoreboardSync] Failed to connect to DB for event #%d: %v", event.ID, err)
			continue
		}

		// Check if required tables exist
		if !eventDB.Migrator().HasTable("users") || !eventDB.Migrator().HasTable("solves") {
			log.Printf("[ScoreboardSync] Event #%d database is not initialized yet. Skipping.", event.ID)
			continue
		}

		var ctfdUsers []CTFdUserScore
		err = eventDB.Raw(`
			SELECT 
				u.email,
				(SELECT COALESCE(SUM(c.value), 0) 
				 FROM solves s 
				 JOIN challenges c ON c.id = s.challenge_id 
				 WHERE s.user_id = u.id) as solve_score,
				(SELECT COALESCE(SUM(a.value), 0) 
				 FROM awards a 
				 WHERE a.user_id = u.id) as award_score,
				(SELECT COUNT(s.id) 
				 FROM solves s 
				 WHERE s.user_id = u.id) as solves_count
			FROM users u
			WHERE u.type = 'user' AND u.banned = false
		`).Scan(&ctfdUsers).Error
		if err != nil {
			log.Printf("[ScoreboardSync] Failed to query scores for event #%d: %v", event.ID, err)
			continue
		}

		for _, cu := range ctfdUsers {
			email := strings.ToLower(strings.TrimSpace(cu.Email))
			if email == "" {
				continue
			}

			score := cu.SolveScore + cu.AwardScore
			solves := cu.SolvesCount

			userScores[email] += score
			userSolves[email] += solves
			if score > 0 || solves > 0 {
				userCompete[email]++
			}
		}
	}

	// 2. Fetch all users from main DB
	var users []models.User
	err = database.DB.Find(&users).Error
	if err != nil {
		log.Printf("[ScoreboardSync] Failed to fetch users: %v", err)
		return
	}

	// 3. Update each user
	for _, user := range users {
		emailKey := strings.ToLower(strings.TrimSpace(user.Email))

		// Fetch achievements to calculate achievement XP
		var achievements []models.Achievement
		err = database.DB.Table("achievements").
			Select("achievements.xp_reward").
			Joins("JOIN user_achievements ON user_achievements.achievement_id = achievements.id").
			Where("user_achievements.user_id = ?", user.ID).
			Scan(&achievements).Error

		achXP := 0
		if err == nil {
			for _, ach := range achievements {
				achXP += ach.XPReward
			}
		}

		ctfXP := userScores[emailKey]
		totalXP := ctfXP + achXP
		totalSolves := userSolves[emailKey]
		totalCompete := userCompete[emailKey]

		// Only save if values changed to prevent unnecessary db writes
		if user.XP != totalXP || user.TaskComplete != totalSolves || user.CtfCompete != totalCompete {
			user.XP = totalXP
			user.TaskComplete = totalSolves
			user.CtfCompete = totalCompete
			err = database.DB.Save(&user).Error
			if err != nil {
				log.Printf("[ScoreboardSync] Failed to update user %s: %v", user.Email, err)
			} else {
				log.Printf("[ScoreboardSync] Updated scores for user %s: XP=%d, Solves=%d, Compete=%d", user.Email, totalXP, totalSolves, totalCompete)
			}
		}
	}

	log.Println("[ScoreboardSync] Scoreboard synchronization completed.")
}

// StartScoreboardSyncScheduler runs the sync periodically in the background
func StartScoreboardSyncScheduler(interval time.Duration) {
	go func() {
		// Wait a little bit for startup recovery to finish
		time.Sleep(10 * time.Second)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		// Run immediately on start
		SyncAllEventsScoreboard()

		for range ticker.C {
			SyncAllEventsScoreboard()
		}
	}()
}
