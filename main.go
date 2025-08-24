package main

import (
	"net/http"

	"br.com.fabiokusaba.urlshortener/api"
	"br.com.fabiokusaba.urlshortener/domain"
	"br.com.fabiokusaba.urlshortener/infrastructure"
	"github.com/labstack/echo"
)

func main() {
	e := echo.New()

	v1g := e.Group("/v1")
	v1g.GET("/health", func(c echo.Context) error {
		return c.String(http.StatusOK, "Health Check!")
	})

	pool := infrastructure.NewPool() // Pool de conexões
	db := infrastructure.NewDB(pool) // Wrapper da infraestrutura
	defer db.Close()

	shortener := domain.NewBase62Shortener(db)

	h := api.NewUrlHandler(shortener)
	h.Register(v1g)

	e.Logger.Fatal(e.Start(":8080"))
}
