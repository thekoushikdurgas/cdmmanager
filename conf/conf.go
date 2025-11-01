package conf

import (
	"os"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
)

var POSTGRES_USER, POSTGRES_PASS, POSTGRES_HOST, POSTGRES_PORT, POSTGRES_DB string

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Error().Msgf("Error loading .env file %s", err.Error())
		return
	}

	POSTGRES_USER = os.Getenv("POSTGRES_USER")
	POSTGRES_PASS = os.Getenv("POSTGRES_PASS")
	POSTGRES_HOST = os.Getenv("POSTGRES_HOST")
	POSTGRES_PORT = os.Getenv("POSTGRES_PORT")
	POSTGRES_DB = os.Getenv("POSTGRES_DB")
}
