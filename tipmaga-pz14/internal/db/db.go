package db

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // драйвер "pgx" для database/sql
)

// Open открывает пул соединений и настраивает его параметры.
func Open(dsn string, maxOpen, maxIdle int, lifetime, idleTime time.Duration) (*sql.DB, error) {
	d, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	// MaxOpenConns — потолок одновременных соединений (защита БД от перегруза)
	// MaxIdleConns — тёплые соединения в простое (экономия handshake)
	// ConnMaxLifetime — ротация (защита от утечек/балансировщиков)
	// ConnMaxIdleTime — закрытие давно простаивающих
	d.SetMaxOpenConns(maxOpen)
	d.SetMaxIdleConns(maxIdle)
	d.SetConnMaxLifetime(lifetime)
	d.SetConnMaxIdleTime(idleTime)

	if err := d.Ping(); err != nil {
		return nil, err
	}
	log.Printf("pool: maxOpen=%d maxIdle=%d lifetime=%s idleTime=%s",
		maxOpen, maxIdle, lifetime, idleTime)
	return d, nil
}
