package config

import (
	"log"
	"os"
	_ "github.com/joho/godotenv/autoload"

	"github.com/vishwakarma-setu-payment/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		log.Fatal("❌ DATABASE_URL is not set")
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to Payment DB: ", err)
	}

	log.Println("✅ Payment Database connected")

	err = DB.AutoMigrate(&models.Transaction{})
	if err != nil {
		log.Fatal("Failed to migrate Payment DB: ", err)
	}
}