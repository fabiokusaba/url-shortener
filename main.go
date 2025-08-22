package main

import (
	"net/http"

	"br.com.fabiokusaba.urlshortener/api"
	"br.com.fabiokusaba.urlshortener/domain"
	"github.com/labstack/echo"
)

func main() {
	e := echo.New()

	v1g := e.Group("/v1")
	v1g.GET("/health", func(c echo.Context) error {
		return c.String(http.StatusOK, "Health Check!")
	})

	shortener := domain.NewBase62Shortener()

	h := api.NewUrlHandler(shortener)
	h.Register(v1g)

	e.Logger.Fatal(e.Start(":8080"))
}
