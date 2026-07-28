package models

import (
	"time"
)

type UserStatus string

const (
	UserStatusActive  UserStatus = "ACTIVE"
	UserStatusPending UserStatus = "PENDING"
	UserStatusBanned  UserStatus = "BANNED"
)

type EventStatus string

const (
	EventStatusPlanning  EventStatus = "PLANNING"
	EventStatusScheduled EventStatus = "SCHEDULED"
	EventStatusActive    EventStatus = "ACTIVE"
	EventStatusCompleted EventStatus = "COMPLETED"
)

type EventMode string

const (
	EventModeSolo EventMode = "SOLO"
	EventModeTeam EventMode = "TEAM"
)

type AdminRole string

const (
	AdminRoleElder  AdminRole = "ELDER"
	AdminRoleEditor AdminRole = "EDITOR"
	AdminRoleJunior AdminRole = "JUNIOR"
)

type NewsStatus string

const (
	NewsStatusDraft     NewsStatus = "DRAFT"
	NewsStatusPublished NewsStatus = "PUBLISHED"
	NewsStatusScheduled NewsStatus = "SCHEDULED"
)

type AchievementRarity string

const (
	RarityCommon    AchievementRarity = "COMMON"
	RarityRare      AchievementRarity = "RARE"
	RarityEpic      AchievementRarity = "EPIC"
	RarityLegendary AchievementRarity = "LEGENDARY"
)

type User struct {
	ID                 uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Firstname          string     `gorm:"not null" json:"firstname"`
	Secondname         string     `gorm:"not null" json:"secondname"`
	Lastname           string     `gorm:"not null" json:"lastname"`
	Nickname           string     `gorm:"unique;not null" json:"nickname"`
	Team               uint       `gorm:"default:0" json:"team"`
	Email              string     `gorm:"unique;not null" json:"email"`
	Contact            string     `gorm:"unique;not null" json:"contact"`
	Organization       string     `gorm:"not null" json:"organization"`
	UniversityID       *uint      `json:"university_id"`
	AvatarPath         string     `gorm:"default:''" json:"avatar_path"`
	Bio                string     `gorm:"default:''" json:"bio"`
	CtfCompete         int        `gorm:"default:0" json:"ctf_compete"`
	TaskComplete       int        `gorm:"default:0" json:"task_complete"`
	XP                 int        `gorm:"default:0" json:"xp"`
	IsAcademicVerified bool       `gorm:"default:false" json:"is_academic_verified"`
	PasswordHash       string     `gorm:"not null" json:"-"`
	UserSecret         string     `gorm:"default:''" json:"-"`
	Status             UserStatus `gorm:"default:'ACTIVE'" json:"status"`
	IsAdmin            bool       `gorm:"default:false" json:"is_admin"`
	CreatedAt          time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
}

type Team struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Teamname   string    `gorm:"unique;not null" json:"teamname"`
	Count      int       `gorm:"default:1" json:"count"`
	Teamlead   uint      `gorm:"not null" json:"teamlead"`
	Rating     int       `gorm:"default:0" json:"rating"`
	LogoPath   string    `gorm:"default:''" json:"logo_path"`
	Bio        string    `gorm:"default:''" json:"bio"`
	InviteCode *string   `gorm:"unique" json:"invite_code"`
	CreatedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
}

type Event struct {
	ID           uint        `gorm:"primaryKey;autoIncrement" json:"id"`
	Name         string      `gorm:"not null" json:"name"`
	Description  string      `gorm:"not null" json:"description"`
	MembersCount int         `gorm:"not null" json:"members_count"`
	ImagePath    string      `gorm:"default:''" json:"image_path"`
	Status       EventStatus `gorm:"default:'PLANNING'" json:"status"`
	Mode         EventMode   `gorm:"default:'TEAM'" json:"mode"`
	Port         int         `gorm:"default:0" json:"port"`
	Subdomain    string      `gorm:"default:''" json:"subdomain"`
	CtfdToken    string      `gorm:"default:''" json:"-"`
	ContainerID  string      `gorm:"default:''" json:"-"`
	CreatedBy    uint        `gorm:"not null" json:"created_by"`
	CreatedAt    time.Time   `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	StartAt      time.Time   `json:"start_at"`
	EndAt        time.Time   `json:"end_at"`
}

type News struct {
	ID        uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Title     string     `gorm:"not null" json:"title"`
	Text      string     `gorm:"not null" json:"text"`
	Status    NewsStatus `gorm:"default:'DRAFT'" json:"status"`
	CreatedBy uint       `gorm:"not null" json:"created_by"`
	CreatedAt time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
}

type Achievement struct {
	ID          uint              `gorm:"primaryKey;autoIncrement" json:"id"`
	Code        string            `gorm:"unique;not null" json:"code"`
	Name        string            `gorm:"not null" json:"name"`
	Description string            `gorm:"not null" json:"description"`
	ImagePath   string            `gorm:"default:''" json:"image_path"`
	Rarity      AchievementRarity `gorm:"default:'COMMON'" json:"rarity"`
	XPReward    int               `gorm:"default:100" json:"xp_reward"`
	CreatedAt   time.Time         `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
}

type UserAchievement struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID        uint      `gorm:"not null" json:"user_id"`
	AchievementID uint      `gorm:"not null" json:"achievement_id"`
	EarnedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"earned_at"`
}

type University struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"unique;not null" json:"name"`
	EmailDomain *string   `json:"email_domain"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
}

type EventTeam struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	EventID    uint      `gorm:"not null" json:"event_id"`
	Teamname   string    `gorm:"not null" json:"teamname"`
	TeamleadID uint      `gorm:"not null" json:"teamlead_id"`
	InviteCode string    `gorm:"unique;not null" json:"invite_code"`
	CreatedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	Members    []User    `gorm:"many2many:event_team_members;" json:"members"`
}

type UserEvent struct {
	ID      uint `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID  uint `gorm:"not null" json:"user_id"`
	EventID uint `gorm:"not null" json:"event_id"`
}

type Admin struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint      `gorm:"not null" json:"user_id"`
	Role       AdminRole `gorm:"default:'JUNIOR'" json:"role"`
	PromotedBy uint      `gorm:"not null" json:"promoted_by"`
}
