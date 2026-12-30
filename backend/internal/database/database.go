package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)
import _ "embed"

//go:embed sql/CVWOSchema.sql
var schema []byte

func Database() {

	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	var db_context = context.Background()
	var db_url = fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s", 
		os.Getenv("PGUSER"), 
		os.Getenv("PGUSER_PASSWORD"),
		os.Getenv("HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)
	conn, err := pgx.Connect2(db_context, db_url, pgx.ConnectOptions2{})

	if err != nil {
		panic(err)
	}

	_, err = conn.Exec(db_context, string(schema))

	if err != nil {
		panic(err)
	}

	defer conn.Close(db_context)
}