package api

import (
	"net/http"

	"br.com.fabiokusaba.urlshortener/domain"
	"github.com/labstack/echo"
)

type UrlRequest struct {
	URL string `json:"url"`
}

type UrlHandler struct {
	shortener domain.Shortener
}

func NewUrlHandler(shortener domain.Shortener) *UrlHandler {
	return &UrlHandler{
		shortener: shortener,
	}
}

func (u *UrlHandler) Register(e *echo.Group) {
	e.POST("shorten", u.HandleShorten)
	e.GET("/:short", u.HandleUrl)
}

func (u *UrlHandler) HandleShorten(c echo.Context) error {
	ctx := c.Request().Context()

	r := &UrlRequest{}
	if err := c.Bind(r); err != nil {
		c.JSON(http.StatusBadRequest, err)
	}

	shortUrl, err := u.shortener.Shorten(ctx, r.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err)
	}

	return c.JSON(http.StatusCreated, shortUrl)
}

func (u *UrlHandler) HandleUrl(c echo.Context) error {
	ctx := c.Request().Context()

	short := c.Param("short")

	url, err := u.shortener.Reverse(ctx, short)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err)
	}

	c.Redirect(http.StatusMovedPermanently, url)

	return nil
}
