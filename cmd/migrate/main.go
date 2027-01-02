package main

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/CuriosityShopCompany/logistics-service/internal/config"
	"github.com/pressly/goose/v3"

	_ "github.com/lib/pq"
)

func main() {
	c := config.New()
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", c.DB_USER, c.DB_PASSWORD, c.DB_HOST, c.DB_PORT, c.DB_NAME)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal(err)
	}
	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatal(err)
	}
}
