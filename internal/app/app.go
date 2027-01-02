package app

import "github.com/CuriosityShopCompany/logistics-service/internal/transport/http"

type App struct {
	router *http.Router
}

func (app *App) ListenAndServe() {
	app.router.Serve()
}

func New() (*App, error) {
	return &App{
		router: http.New(),
	}, nil
}
