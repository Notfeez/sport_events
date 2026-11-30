package db

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func init() {
	var err error
	dsn := "postgres://admin:ADM1N@localhost:5433/sport?sslmode=disable"
	Pool, err = pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal("DB error", err)
	}
	if err := Pool.Ping(context.Background()); err != nil {
		log.Fatal("DB ping error", err)
	}
	log.Println("DB connection established")
}
