package database

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func Env() string {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error Loading .env file")
	}

	Secrect := os.Getenv("SECRET")

	return Secrect
}
