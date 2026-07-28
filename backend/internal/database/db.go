package database

import (
	"log"
	"os"

	"backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() *gorm.DB {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=suai_ctf_user password=suai_ctf_password dbname=suai_ctf_db port=5432 sslmode=disable"
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate tables
	err = DB.AutoMigrate(
		&models.User{},
		&models.Team{},
		&models.Event{},
		&models.News{},
		&models.Achievement{},
		&models.UserAchievement{},
		&models.University{},
		&models.EventTeam{},
		&models.UserEvent{},
		&models.Admin{},
	)
	if err != nil {
		log.Fatalf("Failed to auto migrate database: %v", err)
	}

	log.Println("Database connection established and migrated successfully.")
	return DB
}
