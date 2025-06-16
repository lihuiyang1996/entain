package application

import (
	"entain/domain"
	"fmt"
	"github.com/shopspring/decimal"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"log"
	"time"
)

func InitDB(env *Env) *gorm.DB {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		env.PostgresHost,
		env.PostgresPort,
		env.PostgresUser,
		env.PostgresPassword,
		env.PostgresName,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		PrepareStmt: true,
	})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get generic database object: %v", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Automatically migrate schema for all required models
	if err := db.AutoMigrate(&domain.User{}, &domain.Transaction{}); err != nil {
		log.Fatalf("failed to migrate database schema: %v", err)
	}

	// Insert predefined users with IDs 1, 2, and 3 (only if not exists)
	seedInitialUsers(db)

	return db
}

func seedInitialUsers(db *gorm.DB) {
	users := []domain.User{
		{ID: 1, Balance: decimal.NewFromFloat(100.00)},
		{ID: 2, Balance: decimal.NewFromFloat(50.00)},
		{ID: 3, Balance: decimal.NewFromFloat(75.50)},
	}

	for _, u := range users {
		// Insert user only if it does not already exist (ON CONFLICT DO NOTHING)
		db.Clauses(clause.OnConflict{DoNothing: true}).Create(&u)
	}
}

func CloseDB(db *gorm.DB) {
	if db == nil {
		return
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Printf("error retrieving sql.DB: %v", err)
		return
	}
	if err := sqlDB.Close(); err != nil {
		log.Printf("error closing DB: %v", err)
	}
}
