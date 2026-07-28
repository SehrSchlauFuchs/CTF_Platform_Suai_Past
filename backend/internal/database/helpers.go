package database

import (
	"errors"
	"math"
	"math/rand"
	"strings"
	"time"

	"backend/internal/models"

	"gorm.io/gorm"
)

type UserInfoData struct {
	Firstname    string `json:"firstname"`
	Secondname   string `json:"secondname"`
	Lastname     string `json:"lastname"`
	Nickname     string `json:"nickname"`
	Team         uint   `json:"team"`
	TeamRole     string `json:"team_role"`
	Email        string `json:"email"`
	Organization string `json:"organization"`
	AvatarPath   string `json:"avatar_path"`
	Bio          string `json:"bio"`
	CtfCompete   int    `json:"ctf_compete"`
	TaskComplete int    `json:"task_complete"`
	Contact      string `json:"contact"`
	IsAdmin      bool   `json:"is_admin"`
}

type UserInfoResponse struct {
	ID   uint         `json:"id"`
	Data UserInfoData `json:"data"`
}

func GetUserInfo(userID uint) (*UserInfoResponse, error) {
	var user models.User
	if err := DB.First(&user, userID).Error; err != nil {
		return nil, err
	}

	role := "member"
	if user.Team != 0 {
		var team models.Team
		if err := DB.First(&team, user.Team).Error; err == nil {
			if team.Teamlead == userID {
				role = "lead"
			}
		}
	}

	return &UserInfoResponse{
		ID: userID,
		Data: UserInfoData{
			Firstname:    user.Firstname,
			Secondname:   user.Secondname,
			Lastname:     user.Lastname,
			Nickname:     user.Nickname,
			Team:         user.Team,
			TeamRole:     role,
			Email:        user.Email,
			Organization: user.Organization,
			AvatarPath:   user.AvatarPath,
			Bio:          user.Bio,
			CtfCompete:   user.CtfCompete,
			TaskComplete: user.TaskComplete,
			Contact:      user.Contact,
			IsAdmin:      user.IsAdmin,
		},
	}, nil
}

type EventInfoResponse struct {
	ID   uint                  `json:"id"`
	Data EventInfoResponseData `json:"data"`
}

type EventInfoResponseData struct {
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	MemberCount  int       `json:"member_count"`
	ImagePath    string    `json:"image_path"`
	Status       string    `json:"status"`
	Port         int       `json:"port"`
	Mode         string    `json:"mode"`
	CreatedBy    uint      `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
	StartAt      time.Time `json:"start_at"`
	EndAt        time.Time `json:"end_at"`
}

func AllEvents() ([]EventInfoResponse, error) {
	var events []models.Event
	if err := DB.Find(&events).Error; err != nil {
		return nil, err
	}

	var res []EventInfoResponse
	for _, e := range events {
		res = append(res, EventInfoResponse{
			ID: e.ID,
			Data: EventInfoResponseData{
				Name:         e.Name,
				Description:  e.Description,
				MemberCount:  e.MembersCount,
				ImagePath:    e.ImagePath,
				Status:       string(e.Status),
				Port:         e.Port,
				Mode:         string(e.Mode),
				CreatedBy:    e.CreatedBy,
				CreatedAt:    e.CreatedAt,
				StartAt:      e.StartAt,
				EndAt:        e.EndAt,
			},
		})
	}
	return res, nil
}

type NewsInfoResponse struct {
	ID   uint                 `json:"id"`
	Data NewsInfoResponseData `json:"data"`
}

type NewsInfoResponseData struct {
	Title     string    `json:"title"`
	Text      string    `json:"text"`
	Status    string    `json:"status"`
	CreatedBy uint      `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

func AllNewses() ([]NewsInfoResponse, error) {
	var newses []models.News
	if err := DB.Find(&newses).Error; err != nil {
		return nil, err
	}

	var res []NewsInfoResponse
	for _, n := range newses {
		res = append(res, NewsInfoResponse{
			ID: n.ID,
			Data: NewsInfoResponseData{
				Title:     n.Title,
				Text:      n.Text,
				Status:    string(n.Status),
				CreatedBy: n.CreatedBy,
				CreatedAt: n.CreatedAt,
			},
		})
	}
	return res, nil
}

func CreateTeam(userID uint, teamname, bio, logoPath string) (*models.Team, error) {
	inviteCode := strings.ToUpper(generateRandomString(8))
	team := models.Team{
		Teamname:   teamname,
		Teamlead:   userID,
		Count:      1,
		Bio:        bio,
		LogoPath:   logoPath,
		InviteCode: &inviteCode,
	}

	err := DB.Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.First(&user, userID).Error; err != nil {
			return err
		}

		if user.Team != 0 {
			return errors.New("user already in a team")
		}

		if err := tx.Create(&team).Error; err != nil {
			return err
		}

		user.Team = team.ID
		if err := tx.Save(&user).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return &team, nil
}

func JoinTeam(userID uint, inviteCode string) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		var team models.Team
		if err := tx.Where("invite_code = ?", strings.TrimSpace(inviteCode)).First(&team).Error; err != nil {
			return errors.New("team not found")
		}

		var user models.User
		if err := tx.First(&user, userID).Error; err != nil {
			return err
		}

		if user.Team != 0 && user.Team != team.ID {
			var oldTeam models.Team
			if err := tx.First(&oldTeam, user.Team).Error; err == nil {
				oldTeam.Count = int(math.Max(0, float64(oldTeam.Count-1)))
				tx.Save(&oldTeam)
			}
		}

		user.Team = team.ID
		if err := tx.Save(&user).Error; err != nil {
			return err
		}

		var count int64
		tx.Model(&models.User{}).Where("team = ?", team.ID).Count(&count)
		team.Count = int(count)
		tx.Save(&team)

		return nil
	})
}

func LeaveTeam(userID uint) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.First(&user, userID).Error; err != nil {
			return err
		}

		if user.Team == 0 {
			return errors.New("not in a team")
		}

		teamID := user.Team
		user.Team = 0
		if err := tx.Save(&user).Error; err != nil {
			return err
		}

		var team models.Team
		if err := tx.First(&team, teamID).Error; err == nil {
			var count int64
			tx.Model(&models.User{}).Where("team = ?", teamID).Count(&count)
			team.Count = int(count)

			if count == 0 {
				tx.Delete(&team)
			} else {
				if team.Teamlead == userID {
					var newLead models.User
					if err := tx.Where("team = ?", teamID).First(&newLead).Error; err == nil {
						team.Teamlead = newLead.ID
					} else {
						team.Teamlead = 0
					}
				}
				tx.Save(&team)
			}
		}

		return nil
	})
}

type GlobalScoreboardTeam struct {
	ID       uint   `json:"id"`
	Teamname string `json:"teamname"`
	Count    int    `json:"count"`
	Rating   int    `json:"rating"`
	LogoPath string `json:"logo_path"`
	Bio      string `json:"bio"`
}

func GetGlobalScoreboard() ([]GlobalScoreboardTeam, error) {
	var teams []models.Team
	if err := DB.Order("rating desc").Find(&teams).Error; err != nil {
		return nil, err
	}

	var res []GlobalScoreboardTeam
	for _, team := range teams {
		res = append(res, GlobalScoreboardTeam{
			ID:       team.ID,
			Teamname: team.Teamname,
			Count:    team.Count,
			Rating:   team.Rating,
			LogoPath: team.LogoPath,
			Bio:      team.Bio,
		})
	}
	return res, nil
}

func CreateEventTeam(eventID uint, teamname string, leadID uint) (*models.EventTeam, error) {
	inviteCode := strings.ToUpper(generateRandomString(8))
	eteam := models.EventTeam{
		EventID:    eventID,
		Teamname:   teamname,
		TeamleadID: leadID,
		InviteCode: inviteCode,
	}

	err := DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&eteam).Error; err != nil {
			return err
		}

		var lead models.User
		if err := tx.First(&lead, leadID).Error; err != nil {
			return err
		}

		if err := tx.Model(&eteam).Association("Members").Append(&lead); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return &eteam, nil
}

func JoinEventTeam(userID uint, inviteCode string) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		var eteam models.EventTeam
		if err := tx.Where("invite_code = ?", strings.TrimSpace(inviteCode)).First(&eteam).Error; err != nil {
			return errors.New("event team not found")
		}

		var siblingTeams []models.EventTeam
		tx.Where("event_id = ?", eteam.EventID).Find(&siblingTeams)
		var siblingTeamIDs []uint
		for _, t := range siblingTeams {
			siblingTeamIDs = append(siblingTeamIDs, t.ID)
		}

		var user models.User
		if err := tx.First(&user, userID).Error; err != nil {
			return err
		}

		for _, tID := range siblingTeamIDs {
			var t models.EventTeam
			t.ID = tID
			tx.Model(&t).Association("Members").Delete(&user)
		}

		if err := tx.Model(&eteam).Association("Members").Append(&user); err != nil {
			return err
		}

		return nil
	})
}

type EventTeamResponse struct {
	ID           uint   `json:"id"`
	Teamname     string `json:"teamname"`
	TeamleadID   uint   `json:"teamlead_id"`
	InviteCode   string `json:"invite_code"`
	MembersCount int    `json:"members_count"`
}

func GetEventTeams(eventID uint) ([]EventTeamResponse, error) {
	var eteams []models.EventTeam
	if err := DB.Where("event_id = ?", eventID).Find(&eteams).Error; err != nil {
		return nil, err
	}

	res := []EventTeamResponse{}
	for _, t := range eteams {
		count := DB.Model(&t).Association("Members").Count()
		res = append(res, EventTeamResponse{
			ID:           t.ID,
			Teamname:     t.Teamname,
			TeamleadID:   t.TeamleadID,
			InviteCode:   t.InviteCode,
			MembersCount: int(count),
		})
	}
	return res, nil
}

type AchievementResponse struct {
	ID          uint   `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ImagePath   string `json:"image_path"`
	Rarity      string `json:"rarity"`
	XPReward    int    `json:"xp_reward"`
}

func GetAllAchievements() ([]AchievementResponse, error) {
	var achs []models.Achievement
	if err := DB.Find(&achs).Error; err != nil {
		return nil, err
	}

	var res []AchievementResponse
	for _, ach := range achs {
		res = append(res, AchievementResponse{
			ID:          ach.ID,
			Code:        ach.Code,
			Name:        ach.Name,
			Description: ach.Description,
			ImagePath:   ach.ImagePath,
			Rarity:      string(ach.Rarity),
			XPReward:    ach.XPReward,
		})
	}
	return res, nil
}

type UserAchievementResponse struct {
	ID          uint   `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ImagePath   string `json:"image_path"`
	Rarity      string `json:"rarity"`
	XPReward    int    `json:"xp_reward"`
	EarnedAt    string `json:"earned_at"`
}

func GetUserAchievements(userID uint) ([]UserAchievementResponse, error) {
	var uas []models.UserAchievement
	if err := DB.Where("user_id = ?", userID).Find(&uas).Error; err != nil {
		return nil, err
	}

	var res []UserAchievementResponse
	for _, ua := range uas {
		var ach models.Achievement
		if err := DB.First(&ach, ua.AchievementID).Error; err == nil {
			res = append(res, UserAchievementResponse{
				ID:          ach.ID,
				Code:        ach.Code,
				Name:        ach.Name,
				Description: ach.Description,
				ImagePath:   ach.ImagePath,
				Rarity:      string(ach.Rarity),
				XPReward:    ach.XPReward,
				EarnedAt:    ua.EarnedAt.Format("2006-01-02T15:04:05Z"),
			})
		}
	}
	return res, nil
}

func AwardAchievement(userID uint, achievementCode string) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		var ach models.Achievement
		if err := tx.Where("code = ?", strings.TrimSpace(achievementCode)).First(&ach).Error; err != nil {
			return errors.New("achievement not found")
		}

		var count int64
		tx.Model(&models.UserAchievement{}).Where("user_id = ? AND achievement_id = ?", userID, ach.ID).Count(&count)
		if count > 0 {
			return errors.New("achievement already awarded")
		}

		ua := models.UserAchievement{
			UserID:        userID,
			AchievementID: ach.ID,
		}
		if err := tx.Create(&ua).Error; err != nil {
			return err
		}

		var user models.User
		if err := tx.First(&user, userID).Error; err == nil {
			user.XP += ach.XPReward
			tx.Save(&user)
		}

		return nil
	})
}

func GetUniversitiesList() ([]models.University, error) {
	var unis []models.University
	err := DB.Find(&unis).Error
	return unis, err
}

func LinkUserToUniversity(userID uint, universityID uint) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.First(&user, userID).Error; err != nil {
			return err
		}

		var uni models.University
		if err := tx.First(&uni, universityID).Error; err != nil {
			return err
		}

		user.UniversityID = &uni.ID
		user.Organization = uni.Name

		if uni.EmailDomain != nil && *uni.EmailDomain != "" && strings.HasSuffix(user.Email, *uni.EmailDomain) {
			user.IsAcademicVerified = true
		} else {
			user.IsAcademicVerified = false
		}

		return tx.Save(&user).Error
	})
}

type UniversityScoreboardResponse struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	TotalXP      int    `json:"total_xp"`
	MembersCount int    `json:"members_count"`
}

func GetUniversityScoreboard() ([]UniversityScoreboardResponse, error) {
	var unis []models.University
	if err := DB.Find(&unis).Error; err != nil {
		return nil, err
	}

	var res []UniversityScoreboardResponse
	for _, uni := range unis {
		var totalXP int64
		DB.Model(&models.User{}).Where("university_id = ?", uni.ID).Select("COALESCE(SUM(xp), 0)").Scan(&totalXP)

		var count int64
		DB.Model(&models.User{}).Where("university_id = ?", uni.ID).Count(&count)

		res = append(res, UniversityScoreboardResponse{
			ID:           uni.ID,
			Name:         uni.Name,
			TotalXP:      int(totalXP),
			MembersCount: int(count),
		})
	}

	for i := 0; i < len(res); i++ {
		for j := i + 1; j < len(res); j++ {
			if res[i].TotalXP < res[j].TotalXP {
				res[i], res[j] = res[j], res[i]
			}
		}
	}

	return res, nil
}

func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var seededRand *rand.Rand = rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}

func AddUser(user *models.User) error {
	var count int64
	DB.Model(&models.User{}).Where("email = ?", user.Email).Count(&count)
	if count > 0 {
		return errors.New("email already exists")
	}

	DB.Model(&models.User{}).Where("nickname = ?", user.Nickname).Count(&count)
	if count > 0 {
		return errors.New("nickname already exists")
	}

	DB.Model(&models.User{}).Where("contact = ?", user.Contact).Count(&count)
	if count > 0 {
		return errors.New("contact already exists")
	}

	return DB.Create(user).Error
}

type TeamInfoResponse struct {
	ID   uint                 `json:"id"`
	Data TeamInfoDataResponse `json:"data"`
}

type TeamInfoDataResponse struct {
	Teamname   string   `json:"teamname"`
	Count      int      `json:"count"`
	Teamlead   uint     `json:"teamlead"`
	InviteCode *string  `json:"invite_code,omitempty"`
	Members    []uint   `json:"members"`
}

func GetTeamInfo(teamID uint) (*TeamInfoResponse, error) {
	var team models.Team
	if err := DB.First(&team, teamID).Error; err != nil {
		return nil, err
	}

	var memberIDs []uint
	if err := DB.Model(&models.User{}).Where("team = ?", teamID).Pluck("id", &memberIDs).Error; err != nil {
		return nil, err
	}

	return &TeamInfoResponse{
		ID: teamID,
		Data: TeamInfoDataResponse{
			Teamname:   team.Teamname,
			Count:      team.Count,
			Teamlead:   team.Teamlead,
			InviteCode: team.InviteCode,
			Members:    memberIDs,
		},
	}, nil
}
