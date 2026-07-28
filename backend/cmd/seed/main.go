package main

import (
	"log"
	"time"

	"backend/internal/database"
	"backend/internal/models"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Инициализация БД
	db := database.InitDB()

	// Очистка старых данных
	log.Println("Clearing database...")
	db.Exec("TRUNCATE TABLE users, teams, events, news, achievements, user_achievements, universities, event_teams, user_events, admins RESTART IDENTITY CASCADE")

	// ВУЗы
	log.Println("Seeding universities...")
	uniGuapDomain := "guap.ru"
	uniSpbuDomain := "spbu.ru"
	uniItmoDomain := "itmo.ru"
	uniBmstuDomain := "bmstu.ru"
	unis := []models.University{
		{Name: "ГУАП", EmailDomain: &uniGuapDomain},
		{Name: "СПбГУ", EmailDomain: &uniSpbuDomain},
		{Name: "ИТМО", EmailDomain: &uniItmoDomain},
		{Name: "МГТУ", EmailDomain: &uniBmstuDomain},
	}
	for i := range unis {
		db.Create(&unis[i])
	}

	// Ачивки
	log.Println("Seeding achievements...")
	achievements := []models.Achievement{
		{Code: "WELCOME", Name: "Добро пожаловать!", Description: "Успешно зарегистрировался на платформе.", Rarity: models.RarityCommon, XPReward: 100},
		{Code: "FIRST_BLOOD", Name: "Первая кровь", Description: "Решил задание первым в соревновании.", Rarity: models.RarityEpic, XPReward: 500},
		{Code: "WEB_EXPERT", Name: "Магистр Web", Description: "Решил все задания категории Web.", Rarity: models.RarityRare, XPReward: 300},
		{Code: "SPEEDRUNNER", Name: "Спидраннер", Description: "Решил таск менее чем за 10 минут.", Rarity: models.RarityLegendary, XPReward: 1000},
	}
	for i := range achievements {
		db.Create(&achievements[i])
	}

	// Пользователи
	log.Println("Seeding users...")
	rawUsers := []struct {
		firstname    string
		secondname   string
		lastname     string
		nickname     string
		email        string
		organization string
		password     string
		bio          string
		contact      string
		isAdmin      bool
	}{
		{"admin", "admin", "admin", "admin", "admin@gmail.com", "admin", "admin", "admin", "@admin", true},
		{"Иван", "Петрович", "Кузнецов", "ivan_kz", "ivan.kuznetsov@gmail.com", "ГУАП", "hash123ivan", "Студент, интересуюсь backend-разработкой", "@admsin", false},
		{"Мария", "Андреевна", "Соколова", "mari_soft", "maria.sokolova@gmail.com", "СПбГУ", "hash456maria", "Люблю фронтенд и дизайн", "@admasdin", false},
		{"Дмитрий", "Олегович", "Ильин", "ilyin_dev", "dmitry.ilin@gmail.com", "ГУАП", "hash789dmitry", "Python-разработчик CTF", "@adminfd", false},
		{"Алексей", "Игоревич", "Смирнов", "smir_nov", "alexey.smirnov@gmail.com", "МГТУ", "hash321alex", "Геймдев и немного мобильная разработка", "@admina", false},
		{"Екатерина", "Владимировна", "Морозова", "kat_mrz", "ekaterina.morozova@gmail.com", "ИТМО", "hash999katya", "Математик, люблю ML и аналитические задачи", "@adminf", false},
	}

	var firstUserID uint = 0
	for _, u := range rawUsers {
		hashed, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("failed to hash password: %v", err)
		}

		user := models.User{
			Firstname:    u.firstname,
			Secondname:   u.secondname,
			Lastname:     u.lastname,
			Nickname:     u.nickname,
			Email:        u.email,
			Organization: u.organization,
			PasswordHash: string(hashed),
			Bio:          u.bio,
			Contact:      u.contact,
			IsAdmin:      u.isAdmin,
		}

		// Привязка к ВУЗу
		for _, uni := range unis {
			if uni.Name == u.organization {
				user.UniversityID = &uni.ID
				user.IsAcademicVerified = true
				break
			}
		}

		db.Create(&user)
		if u.isAdmin {
			firstUserID = user.ID
		}
	}

	if firstUserID == 0 {
		firstUserID = 1
	}

	// Новости
	log.Println("Seeding news...")
	news := []models.News{
		{Title: "Запуск нового сезона CTF", Text: "Мы открываем новый сезон соревнований! Участников ждут обновленные задания и новые форматы.", Status: models.NewsStatusPublished, CreatedBy: firstUserID},
		{Title: "Обновление платформы", Text: "Мы переработали серверную часть и ускорили работу API. Также исправлены ошибки в системе команд.", Status: models.NewsStatusPublished, CreatedBy: firstUserID},
		{Title: "Набор волонтёров", Text: "Команде проекта требуются волонтёры для помощи в организации офлайн-этапа. Все желающие могут подать заявку.", Status: models.NewsStatusPublished, CreatedBy: firstUserID},
		{Title: "Добавлены новые курсы по кибербезопасности", Text: "Теперь на платформе доступны обучающие курсы по OSINT, веб-безопасности и реверс-инжинирингу.", Status: models.NewsStatusPublished, CreatedBy: firstUserID},
		{Title: "Предстоящий турнир", Text: "Через две недели пройдет турнир между командами университета. Подробности и регистрация — на сайте.", Status: models.NewsStatusPublished, CreatedBy: firstUserID},
	}
	for i := range news {
		db.Create(&news[i])
	}

	// Ивенты
	log.Println("Seeding events...")
	parseTime := func(s string) time.Time {
		t, _ := time.Parse("2006-01-02 15:04:05", s)
		return t
	}
	events := []models.Event{
		{Name: "Cyber Arena 2025", Description: "Крупный университетский турнир по кибербезопасности с участием нескольких вузов.", MembersCount: 150, Status: models.EventStatusScheduled, CreatedBy: firstUserID, StartAt: parseTime("2025-12-02 10:00:00"), EndAt: parseTime("2025-12-08 20:00:00")},
		{Name: "Web Security Challenge", Description: "Соревнование, посвящённое уязвимостям веб-приложений и практическим заданиям.", MembersCount: 80, Status: models.EventStatusScheduled, CreatedBy: firstUserID, StartAt: parseTime("2025-04-05 09:00:00"), EndAt: parseTime("2025-08-05 18:00:00")},
		{Name: "CTF Beginners Cup", Description: "Ивент для новичков, который поможет освоить основы CTF и попробовать себя в разных категориях.", MembersCount: 120, Status: models.EventStatusActive, CreatedBy: firstUserID, StartAt: parseTime("2025-02-21 12:00:00"), EndAt: parseTime("2025-08-21 17:00:00")},
		{Name: "Reverse Engineering Day", Description: "Однодневное интенсивное соревнование по реверс-инжинирингу и бинарному анализу.", MembersCount: 60, Status: models.EventStatusCompleted, CreatedBy: firstUserID, StartAt: parseTime("2025-12-10 11:00:00"), EndAt: parseTime("2026-05-10 19:00:00")},
		{Name: "Night Hack Quest", Description: "Ночной марафон с заданиями разных категорий, ориентированный на опытных участников.", MembersCount: 90, Status: models.EventStatusPlanning, CreatedBy: firstUserID, StartAt: parseTime("2026-12-03 23:00:00"), EndAt: parseTime("2026-12-04 06:00:00")},
	}
	for i := range events {
		db.Create(&events[i])
	}

	log.Println("Database seeded successfully!")
}
