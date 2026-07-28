package main

import (
	"log"
	"os"
	"time"

	"backend/internal/database"
	"backend/internal/handlers"
	"backend/internal/orchestrator"

	"github.com/gin-gonic/gin"
)

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin == "http://localhost:5173" || origin == "http://localhost:8040" || origin == "http://0.0.0.0:5173" || origin == "http://localhost" || origin == "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		}
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func main() {
	// Инициализируем базу данных
	database.InitDB()

	// Восстанавливаем контейнеры активных соревнований
	orchestrator.RecoverActiveContainers()

	// Запускаем периодическую синхронизацию скорборда (каждые 2 минуты)
	orchestrator.StartScoreboardSyncScheduler(2 * time.Minute)

	// Настраиваем режим Gin
	gin.SetMode(gin.DebugMode)
	r := gin.Default()

	// Раздача статических файлов
	r.Static("/uploads", "./uploads")

	// CORS Middleware
	r.Use(CORSMiddleware())

	// Публичные эндпоинты авторизации
	r.POST("/login", handlers.Login)
	r.POST("/register", handlers.Register)
	r.POST("/logout", handlers.Logout)

	// Публичные эндпоинты просмотра контента
	r.GET("/user", handlers.GetUser)
	r.GET("/users", handlers.ListUsers)
	r.GET("/events", handlers.GetEvents)
	r.GET("/events/:event_id", handlers.GetEventDetail)
	r.GET("/news", handlers.GetNews)
	r.GET("/team", handlers.GetTeam)
	r.GET("/teams/scoreboard", handlers.GetGlobalScoreboard)
	r.GET("/teams/:team_id", handlers.GetTeamDetail)
	r.GET("/events/:event_id/teams", handlers.ListEventTeams)
	r.GET("/achievements", handlers.GetAchievements)
	r.GET("/achievements/user/:user_id", handlers.GetUserAchievements)
	r.GET("/universities", handlers.GetUniversities)
	r.GET("/universities/scoreboard", handlers.GetUniversityScoreboard)

	// Защищенные эндпоинты (требуют JWT авторизацию)
	authorized := r.Group("")
	authorized.Use(handlers.AuthMiddleware())
	{
		authorized.GET("/refresh", handlers.Refresh)
		authorized.GET("/profile", handlers.GetProfile)
		authorized.POST("/teams", handlers.CreateTeam)
		authorized.POST("/teams/join", handlers.JoinTeam)
		authorized.POST("/teams/leave", handlers.LeaveTeam)
		authorized.POST("/events", handlers.CreateEvent)
		authorized.PUT("/events/:event_id", handlers.UpdateEvent)
		authorized.POST("/events/:event_id/teams", handlers.CreateEventTeam)
		authorized.POST("/events/:event_id/teams/join", handlers.JoinEventTeam)
		authorized.POST("/admin/achievements/award", handlers.AwardAchievement)
		authorized.POST("/universities/link", handlers.LinkUniversity)
		authorized.POST("/user/avatar", handlers.UploadAvatar)
	}

	// Запуск веб-сервера
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	log.Printf("Starting SUAI-CTF backend server on port %s...", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
