package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DB_HOST     string
	DB_PORT     string
	DB_USER     string
	DB_PASSWORD string
	DB_NAME     string
}

func New() Config {
	if err := godotenv.Load(); err != nil {
		log.Println(".env not found, using system environment")
	}

	configs := Config{}
	configs.loadDatabaseConfigs()

	return configs
}

func (c *Config) loadDatabaseConfigs() {
	dbHost, ok := os.LookupEnv("DB_HOST")
	if !ok {
		dbHost = "db"
		log.Println("Not found DB_HOST, used defalut (db)")
	}
	dbPort, ok := os.LookupEnv("DB_PORT")
	if !ok {
		dbPort = "5432"
		log.Println("Not found DB_PORT, used default (5432)")
	}
	dbUser, ok := os.LookupEnv("DB_USER")
	if !ok {
		dbUser = "user"
		log.Println("Not found DB_USER, used default (user)")
	}
	dbPassword, ok := os.LookupEnv("DB_PASSWORD")
	if !ok {
		dbPassword = "changeme"
		log.Println("Not found DB_PASSWORD, used default (changeme)")
	}
	dbName, ok := os.LookupEnv("DB_NAME")
	if !ok {
		dbPort = "logistics_service"
		log.Println("Not found DB_NAME, used default (logistics_service)")
	}

	c.DB_HOST = dbHost
	c.DB_PORT = dbPort
	c.DB_USER = dbUser
	c.DB_PASSWORD = dbPassword
	c.DB_NAME = dbName
}
