package domain

import (
	"errors"
	"net/url"
)

var ErrInvalidUrlFormat = errors.New("invalid URL format")

type URL struct {
	Url      string `json:"url"`
	ShortUrl string `json:"shortUrl"`
}

func NewURL(longUrl string) (*URL, error) {
	// Verificando se a URL é válida e possui um schema válido
	if u, err := url.ParseRequestURI(longUrl); err != nil || u.Scheme == "" || u.Host == "" {
		return nil, ErrInvalidUrlFormat
	}

	return &URL{
		Url: longUrl,
	}, nil
}

type Shortener interface {
	Shorten(longUrl string) (URL, error)
}

type Base62Shortener struct {
}

func NewBase62Shortener() *Base62Shortener {
	return &Base62Shortener{}
}

func (s *Base62Shortener) Shorten(longUrl string) (URL, error) {
	// Verificar se a url já existe? Se sim, devolvemos ao usuário
	// Se a url não existir precisamos armazenar no banco de dados
	// Por fim, converter o id para Base62
	return URL{
		Url:      longUrl,
		ShortUrl: "http://fabiokusaba.com.br",
	}, nil
}
