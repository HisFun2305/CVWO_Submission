package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func Database() {
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	var db_url = fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s", 
		os.Getenv("PGUSER"), 
		os.Getenv("PGUSER_PASSWORD"),
		os.Getenv("HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)
	conn, err := pgx.Connect2(context.Background(), db_url, pgx.ConnectOptions2{})

	if err != nil {
		panic(err)
	}

	defer conn.Close(context.Background())
}