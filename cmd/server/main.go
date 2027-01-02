package main

import (
	"fmt"

	"github.com/CuriosityShopCompany/logistics-service/internal/app"
)

func main() {
	app, err := app.New()
	if err != nil {
		panic(fmt.Sprintf("Failed to start logistics service: %v", err))
	}

	app.ListenAndServe()
}
