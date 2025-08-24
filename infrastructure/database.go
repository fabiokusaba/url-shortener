package infrastructure

import (
	"context"
	"log"

	"br.com.fabiokusaba.urlshortener/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool() *pgxpool.Pool {
	dbpool, err := pgxpool.New(context.Background(),
		"postgres://db_user:db_password@localhost:5432/urlshortener?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	return dbpool
}

func NewDB(pool *pgxpool.Pool) *DB {
	return &DB{
		pool: pool,
	}
}

func (db *DB) Close() {
	db.pool.Close()
}

type DB struct {
	pool *pgxpool.Pool
}

func (db *DB) Persist(ctx context.Context, url domain.URL) (int64, error) {
	var id int64
	r := db.pool.QueryRow(ctx, "insert into url(url) values($1) returning id", url)
	if err := r.Scan(&id); err != nil {
		return -1, err
	}
	return id, nil
}

func (db *DB) GetIdByUrl(ctx context.Context, url string) (int64, error) {
	var id int64
	r := db.pool.QueryRow(ctx, "select id from url where url= $1", url)
	if err := r.Scan(&id); err != nil {
		return -1, err
	}
	return id, nil
}

func (db *DB) GetById(ctx context.Context, id int64) (string, error) {
	var url string

	r := db.pool.QueryRow(ctx, "select url from url where id = $1", id)
	if err := r.Scan(&url); err != nil {
		return "", err
	}

	return url, nil
}
