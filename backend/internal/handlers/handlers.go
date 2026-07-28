package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"backend/internal/auth"
	"backend/internal/database"
	"backend/internal/models"
	"backend/internal/orchestrator"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Auth Requests
type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Nickname        string `json:"nickname" binding:"required"`
	Firstname       string `json:"firstname" binding:"required"`
	Secondname      string `json:"secondname" binding:"required"`
	Lastname        string `json:"lastname" binding:"required"`
	University      string `json:"university" binding:"required"`
	Email           string `json:"email" binding:"required"`
	Contact         string `json:"contact" binding:"required"`
	Password        string `json:"password" binding:"required"`
	ConfirmPassword string `json:"confirmPassword" binding:"required"`
}

// Team Requests
type CreateTeamRequest struct {
	Teamname string `json:"teamname" binding:"required"`
	Bio      string `json:"bio"`
	LogoPath string `json:"logo_path"`
}

type JoinTeamRequest struct {
	InviteCode string `json:"invite_code" binding:"required"`
}

// Event Team Requests
type CreateEventTeamRequest struct {
	Teamname string `json:"teamname" binding:"required"`
}

type JoinEventTeamRequest struct {
	InviteCode string `json:"invite_code" binding:"required"`
}

// University Requests
type LinkUniversityRequest struct {
	UniversityID uint `json:"university_id" binding:"required"`
}

// Achievement Requests
type AwardAchievementRequest struct {
	UserID          uint   `json:"user_id" binding:"required"`
	AchievementCode string `json:"achievement_code" binding:"required"`
}

// Event Requests
type CreateEventRequest struct {
	Name         string    `json:"name" binding:"required"`
	Description  string    `json:"description" binding:"required"`
	StartAt      time.Time `json:"start_at" binding:"required"`
	EndAt        time.Time `json:"end_at" binding:"required"`
	MembersCount int       `json:"members_count"`
	ImagePath    string    `json:"image_path"`
	Status       string    `json:"status"`
	Mode         string    `json:"mode"`
}

type UpdateEventRequest struct {
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	StartAt      time.Time `json:"start_at"`
	EndAt        time.Time `json:"end_at"`
	MembersCount int       `json:"members_count"`
	ImagePath    string    `json:"image_path"`
	Status       string    `json:"status"`
	Mode         string    `json:"mode"`
}


// Handlers
func Login(c *gin.Context) {
	var body LoginRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	var user models.User
	if err := database.DB.Where("email = ?", body.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неверный логин или пароль"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(body.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неверный логин или пароль"})
		return
	}

	token, err := auth.CreateAccessToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Ошибка генерации токена"})
		return
	}

	profile, err := database.GetUserInfo(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Ошибка получения профиля"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"accessToken": token,
		"user":        profile,
	})
}

func Register(c *gin.Context) {
	var body RegisterRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	if body.Password != body.ConfirmPassword {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Пароли не совпадают"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Ошибка хеширования пароля"})
		return
	}

	user := models.User{
		Nickname:     body.Nickname,
		Firstname:    body.Firstname,
		Secondname:   body.Secondname,
		Lastname:     body.Lastname,
		Email:        body.Email,
		Contact:      body.Contact,
		Organization: body.University,
		PasswordHash: string(hashedPassword),
		Bio:          "",
	}

	if err := database.AddUser(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	token, err := auth.CreateAccessToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Ошибка генерации токена"})
		return
	}

	profile, err := database.GetUserInfo(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Ошибка получения профиля"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"accessToken": token,
		"user":        profile,
	})
}

func Logout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Успешно"})
}

func Refresh(c *gin.Context) {
	currentUserVal, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неавторизован"})
		return
	}
	user := currentUserVal.(models.User)

	token, err := auth.CreateAccessToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Ошибка генерации токена"})
		return
	}

	profile, err := database.GetUserInfo(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Ошибка получения профиля"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"accessToken": token,
		"user":        profile,
	})
}

func GetProfile(c *gin.Context) {
	currentUserVal, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неавторизован"})
		return
	}
	user := currentUserVal.(models.User)

	profile, err := database.GetUserInfo(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
		return
	}

	c.JSON(http.StatusOK, profile)
}

func GetUser(c *gin.Context) {
	userIDStr := c.Query("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Некорректный ID пользователя"})
		return
	}

	profile, err := database.GetUserInfo(uint(userID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Пользователь не найден"})
		return
	}

	c.JSON(http.StatusOK, profile)
}

func GetEvents(c *gin.Context) {
	isAdmin := false
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			tokenString := parts[1]
			userID, err := auth.DecodeToken(tokenString)
			if err == nil {
				var user models.User
				if database.DB.First(&user, userID).Error == nil {
					isAdmin = user.IsAdmin
				}
			}
		}
	}

	var events []models.Event
	query := database.DB
	if !isAdmin {
		query = query.Where("status != ?", "PLANNING")
	}

	if err := query.Find(&events).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
		return
	}

	var res []database.EventInfoResponse
	for _, e := range events {
		res = append(res, database.EventInfoResponse{
			ID: e.ID,
			Data: database.EventInfoResponseData{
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
	c.JSON(http.StatusOK, res)
}

func GetEventDetail(c *gin.Context) {
	eventIDStr := c.Param("event_id")
	eventID, err := strconv.ParseUint(eventIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Некорректный ID события"})
		return
	}

	var event models.Event
	if err := database.DB.First(&event, eventID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Событие не найдено"})
		return
	}

	isAdmin := false
	authHeader := c.GetHeader("Authorization")
	var currentUserID uint = 0
	if authHeader != "" {
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			tokenString := parts[1]
			uID, err := auth.DecodeToken(tokenString)
			if err == nil {
				currentUserID = uID
				var user models.User
				if database.DB.First(&user, uID).Error == nil {
					isAdmin = user.IsAdmin
				}
			}
		}
	}

	if event.Status == models.EventStatus("PLANNING") && !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"detail": "Нет доступа к этому событию"})
		return
	}

	var userTeamName string = ""
	var userTeamInviteCode string = ""
	var userTeamID uint = 0
	if currentUserID > 0 {
		var eventTeams []models.EventTeam
		database.DB.Where("event_id = ?", event.ID).Find(&eventTeams)
		for _, et := range eventTeams {
			var count int64
			database.DB.Table("event_team_members").Where("event_team_id = ? AND user_id = ?", et.ID, currentUserID).Count(&count)
			if count > 0 {
				userTeamName = et.Teamname
				userTeamInviteCode = et.InviteCode
				userTeamID = et.ID
				break
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"id": event.ID,
		"data": gin.H{
			"name":         event.Name,
			"description":  event.Description,
			"member_count": event.MembersCount,
			"image_path":   event.ImagePath,
			"status":       string(event.Status),
			"port":         event.Port,
			"mode":         string(event.Mode),
			"created_by":    event.CreatedBy,
			"created_at":    event.CreatedAt,
			"start_at":      event.StartAt,
			"end_at":        event.EndAt,
		},
		"user_registration": gin.H{
			"is_registered": userTeamID > 0,
			"team_id":       userTeamID,
			"team_name":     userTeamName,
			"invite_code":   userTeamInviteCode,
		},
	})
}

func CreateEvent(c *gin.Context) {
	currentUserVal, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неавторизован"})
		return
	}
	user := currentUserVal.(models.User)
	if !user.IsAdmin {
		c.JSON(http.StatusForbidden, gin.H{"detail": "Доступ только для администраторов"})
		return
	}

	var body CreateEventRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	status := models.EventStatus("PLANNING")
	if body.Status != "" {
		status = models.EventStatus(body.Status)
	}

	mode := models.EventMode("TEAM")
	if body.Mode != "" {
		mode = models.EventMode(body.Mode)
	}

	event := models.Event{
		Name:         body.Name,
		Description:  body.Description,
		MembersCount: body.MembersCount,
		ImagePath:    body.ImagePath,
		Status:       status,
		Mode:         mode,
		CreatedBy:    user.ID,
		StartAt:      body.StartAt,
		EndAt:        body.EndAt,
	}

	if err := database.DB.Create(&event).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
		return
	}

	// Dynamic port and subdomain setup
	event.Port = int(8000 + event.ID)
	event.Subdomain = fmt.Sprintf("event-%d", event.ID)
	database.DB.Save(&event)

	c.JSON(http.StatusOK, event)
}

func UpdateEvent(c *gin.Context) {
	currentUserVal, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неавторизован"})
		return
	}
	user := currentUserVal.(models.User)
	if !user.IsAdmin {
		c.JSON(http.StatusForbidden, gin.H{"detail": "Доступ только для администраторов"})
		return
	}

	eventIDStr := c.Param("event_id")
	eventID, err := strconv.ParseUint(eventIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Некорректный ID события"})
		return
	}

	var event models.Event
	if err := database.DB.First(&event, eventID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Событие не найдено"})
		return
	}

	var body UpdateEventRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	oldStatus := event.Status

	if body.Name != "" {
		event.Name = body.Name
	}
	if body.Description != "" {
		event.Description = body.Description
	}
	if !body.StartAt.IsZero() {
		event.StartAt = body.StartAt
	}
	if !body.EndAt.IsZero() {
		event.EndAt = body.EndAt
	}
	if body.MembersCount >= 0 {
		event.MembersCount = body.MembersCount
	}
	if body.ImagePath != "" {
		event.ImagePath = body.ImagePath
	}
	if body.Status != "" {
		event.Status = models.EventStatus(body.Status)
	}
	if body.Mode != "" {
		event.Mode = models.EventMode(body.Mode)
	}

	if err := database.DB.Save(&event).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
		return
	}

	// Trigger orchestration if transitioning to SCHEDULED or ACTIVE
	if (event.Status == models.EventStatusScheduled || event.Status == models.EventStatusActive) &&
		(oldStatus != models.EventStatusScheduled && oldStatus != models.EventStatusActive || event.ContainerID == "") {
		go func(evt models.Event) {
			log.Printf("[Handler] Status transition to %s, starting CTFd container...", evt.Status)
			if err := orchestrator.StartCtfdContainer(&evt); err != nil {
				log.Printf("[Handler] Orchestration error: %v", err)
			}
		}(event)
	}

	c.JSON(http.StatusOK, event)
}

func GetNews(c *gin.Context) {
	news, err := database.AllNewses()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, news)
}

func GetTeam(c *gin.Context) {
	teamIDStr := c.DefaultQuery("team_id", "1")
	teamID, err := strconv.ParseUint(teamIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Некорректный ID команды"})
		return
	}

	team, err := database.GetTeamInfo(uint(teamID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Команда не найдена"})
		return
	}

	c.JSON(http.StatusOK, team)
}

func CreateTeam(c *gin.Context) {
	currentUserVal, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неавторизован"})
		return
	}
	user := currentUserVal.(models.User)

	var body CreateTeamRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	team, err := database.CreateTeam(user.ID, body.Teamname, body.Bio, body.LogoPath)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	c.JSON(http.StatusOK, team)
}

func JoinTeam(c *gin.Context) {
	currentUserVal, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неавторизован"})
		return
	}
	user := currentUserVal.(models.User)

	var body JoinTeamRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	err := database.JoinTeam(user.ID, body.InviteCode)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Вы успешно вступили в команду"})
}

func LeaveTeam(c *gin.Context) {
	currentUserVal, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неавторизован"})
		return
	}
	user := currentUserVal.(models.User)

	err := database.LeaveTeam(user.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Вы успешно вышли из команды"})
}

func GetGlobalScoreboard(c *gin.Context) {
	scoreboard, err := database.GetGlobalScoreboard()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, scoreboard)
}

func GetTeamDetail(c *gin.Context) {
	teamIDStr := c.Param("team_id")
	teamID, err := strconv.ParseUint(teamIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Некорректный ID команды"})
		return
	}

	team, err := database.GetTeamInfo(uint(teamID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Команда не найдена"})
		return
	}

	c.JSON(http.StatusOK, team)
}

func CreateEventTeam(c *gin.Context) {
	currentUserVal, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неавторизован"})
		return
	}
	user := currentUserVal.(models.User)

	eventIDStr := c.Param("event_id")
	eventID, err := strconv.ParseUint(eventIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Некорректный ID события"})
		return
	}

	var body CreateEventTeamRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	eteam, err := database.CreateEventTeam(uint(eventID), body.Teamname, user.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	// Dynamic CTFd Sync
	go func(evtID uint, usr models.User, et *models.EventTeam) {
		_ = orchestrator.SyncParticipant(evtID, &usr, et)
	}(uint(eventID), user, eteam)

	c.JSON(http.StatusOK, eteam)
}

func JoinEventTeam(c *gin.Context) {
	currentUserVal, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неавторизован"})
		return
	}
	user := currentUserVal.(models.User)

	var body JoinEventTeamRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	var eteam models.EventTeam
	_ = database.DB.Where("invite_code = ?", strings.TrimSpace(body.InviteCode)).First(&eteam).Error

	err := database.JoinEventTeam(user.ID, body.InviteCode)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	// Dynamic CTFd Sync
	if eteam.ID > 0 {
		go func(evtID uint, usr models.User, et models.EventTeam) {
			_ = orchestrator.SyncParticipant(evtID, &usr, &et)
		}(eteam.EventID, user, eteam)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Вы успешно вступили во временную команду"})
}

func ListEventTeams(c *gin.Context) {
	eventIDStr := c.Param("event_id")
	eventID, err := strconv.ParseUint(eventIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Некорректный ID события"})
		return
	}

	eteams, err := database.GetEventTeams(uint(eventID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
		return
	}

	c.JSON(http.StatusOK, eteams)
}

func GetAchievements(c *gin.Context) {
	achs, err := database.GetAllAchievements()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, achs)
}

func GetUserAchievements(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Некорректный ID пользователя"})
		return
	}

	achs, err := database.GetUserAchievements(uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
		return
	}

	c.JSON(http.StatusOK, achs)
}

func AwardAchievement(c *gin.Context) {
	currentUserVal, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неавторизован"})
		return
	}
	user := currentUserVal.(models.User)

	if !user.IsAdmin {
		c.JSON(http.StatusForbidden, gin.H{"detail": "Доступ запрещен"})
		return
	}

	var body AwardAchievementRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	err := database.AwardAchievement(body.UserID, body.AchievementCode)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Достижение успешно выдано"})
}

func GetUniversities(c *gin.Context) {
	unis, err := database.GetUniversitiesList()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, unis)
}

func LinkUniversity(c *gin.Context) {
	currentUserVal, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неавторизован"})
		return
	}
	user := currentUserVal.(models.User)

	var body LinkUniversityRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	err := database.LinkUserToUniversity(user.ID, body.UniversityID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Университет успешно привязан"})
}

func GetUniversityScoreboard(c *gin.Context) {
	scoreboard, err := database.GetUniversityScoreboard()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, scoreboard)
}

func ListUsers(c *gin.Context) {
	sortBy := c.DefaultQuery("sort_by", "xp")
	search := c.Query("query")

	var users []models.User
	query := database.DB.Where("is_admin = ?", false)

	if search != "" {
		searchTerm := "%" + search + "%"
		query = query.Where("nickname LIKE ? OR firstname LIKE ? OR lastname LIKE ?", searchTerm, searchTerm, searchTerm)
	}

	if sortBy == "achievements" {
		query = query.Select("users.*, (SELECT COUNT(*) FROM user_achievements WHERE user_achievements.user_id = users.id) as achievement_count").Order("achievement_count DESC")
	} else {
		query = query.Order("xp DESC")
	}

	if err := query.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Ошибка получения списка пользователей"})
		return
	}

	type UserItem struct {
		ID           uint   `json:"id"`
		Nickname     string `json:"nickname"`
		Firstname    string `json:"firstname"`
		Secondname   string `json:"secondname"`
		Lastname     string `json:"lastname"`
		XP           int    `json:"xp"`
		CtfCompete   int    `json:"ctf_compete"`
		TaskComplete int    `json:"task_complete"`
		AvatarPath   string `json:"avatar_path"`
		Bio          string `json:"bio"`
	}

	response := make([]UserItem, 0)
	for _, u := range users {
		response = append(response, UserItem{
			ID:           u.ID,
			Nickname:     u.Nickname,
			Firstname:    u.Firstname,
			Secondname:   u.Secondname,
			Lastname:     u.Lastname,
			XP:           u.XP,
			CtfCompete:   u.CtfCompete,
			TaskComplete: u.TaskComplete,
			AvatarPath:   u.AvatarPath,
			Bio:          u.Bio,
		})
	}

	c.JSON(http.StatusOK, response)
}

func UploadAvatar(c *gin.Context) {
	currentUserVal, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "Неавторизован"})
		return
	}
	user := currentUserVal.(models.User)

	file, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Файл не найден"})
		return
	}

	uploadDir := "./uploads/avatars"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Не удалось создать папку загрузок"})
		return
	}

	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("avatar_%d_%d%s", user.ID, time.Now().Unix(), ext)
	filePath := filepath.Join(uploadDir, filename)

	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Не удалось сохранить файл"})
		return
	}

	avatarPathWeb := fmt.Sprintf("/uploads/avatars/%s", filename)
	user.AvatarPath = avatarPathWeb
	if err := database.DB.Model(&user).Update("avatar_path", avatarPathWeb).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Не удалось обновить путь к аватарке в БД"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Аватарка успешно обновлена",
		"avatar_path": avatarPathWeb,
	})
}


