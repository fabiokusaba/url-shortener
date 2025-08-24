package domain

import (
	"context"
	"errors"
	"net/url"
	"strings"
)

var ErrInvalidUrlFormat = errors.New("invalid URL format")

type URL struct {
	Url      string `json:"url"`
	ShortUrl string `json:"shortUrl"`
}

func NewURL(longUrl string) (URL, error) {
	// Verificando se a URL é válida e possui um schema válido
	if u, err := url.ParseRequestURI(longUrl); err != nil || u.Scheme == "" || u.Host == "" {
		return URL{}, ErrInvalidUrlFormat
	}

	return URL{
		Url: longUrl,
	}, nil
}

type Shortener interface {
	Shorten(ctx context.Context, longUrl string) (URL, error)
	Reverse(ctx context.Context, suffix string) (string, error)
}

type Base62Shortener struct {
	db Storage
}

func NewBase62Shortener(db Storage) *Base62Shortener {
	return &Base62Shortener{
		db: db,
	}
}

func (s *Base62Shortener) Reverse(ctx context.Context, suffix string) (string, error) {
	id, err := convertToDecimal(suffix)
	if err != nil {
		return "", err
	}

	// TODO: adicionar cache layer

	u, err := s.db.GetById(ctx, id)
	if err != nil {
		return "", err
	}

	return u, nil
}

func (s *Base62Shortener) Shorten(ctx context.Context, longUrl string) (URL, error) {
	// Verificar se a url é válida
	u, err := NewURL(longUrl)
	if err != nil {
		return URL{}, err
	}

	// Verificar se a url já existe? Se sim, devolvemos ao usuário
	dbId, err := s.db.GetIdByUrl(ctx, longUrl)
	if err != nil {
		// Se a url não existir precisamos armazenar no banco de dados
		pId, err := s.db.Persist(ctx, u)
		if err != nil {
			return URL{}, err
		}
		dbId = pId
	}

	// Por fim, converter o id para Base62
	base62 := convertToBase62(dbId)

	// Atualizar a short url
	u.ShortUrl = "http://localhost:8080/v1/" + base62

	return u, nil
}

type Storage interface {
	GetIdByUrl(ctx context.Context, url string) (int64, error)
	Persist(ctx context.Context, url URL) (int64, error)
	GetById(ctx context.Context, id int64) (string, error)
}

const base62chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func convertToBase62(decimal int64) string {
	if decimal == 0 {
		return "0"
	}

	b62 := ""

	numerator := decimal

	for numerator > 0 {
		remainder := numerator % 62
		b62 = string(base62chars[remainder]) + b62
		numerator = numerator / 62
	}

	return b62
}

func convertToDecimal(base62 string) (int64, error) {
	if base62 == "0" {
		return 0, nil
	}

	var result int64

	for _, c := range base62 {
		idx := strings.IndexRune(base62chars, c)

		if idx < 0 {
			return -1, errors.New("invalid base62 encoding")
		}

		result = result*62 + int64(idx)
	}

	return result, nil
}
