package database

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/muhammadidrusalawi/soundtify/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB() {
	dbName := os.Getenv("DB_NAME")

	defaultDSN := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=postgres port=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_SSL_MODE"),
	)

	defaultDB, err := gorm.Open(postgres.Open(defaultDSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatal("failed to connect to default database:", err)
	}

	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = ?)`
	if err := defaultDB.Raw(query, dbName).Scan(&exists).Error; err != nil {
		log.Fatal("failed to check database existence:", err)
	}

	if !exists {
		fmt.Printf("Database '%s' does not exist. Create it? (y/n): ", dbName)

		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))

		if input == "y" {
			createQuery := fmt.Sprintf(`CREATE DATABASE "%s"`, dbName)
			if err := defaultDB.Exec(createQuery).Error; err != nil {
				log.Fatal("failed to create database:", err)
			}
			log.Println("database created:", dbName)
		} else {
			log.Fatal("database not created. exiting.")
		}
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		dbName,
		os.Getenv("DB_PORT"),
		os.Getenv("DB_SSL_MODE"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	DB = db

	if err := DB.AutoMigrate(&model.User{}, &model.Playlist{}, &model.PlaylistSong{}, &model.Favorite{}, &model.History{}); err != nil {
		log.Fatal("failed to migrate:", err)
	}

	log.Println("database connected")
}
