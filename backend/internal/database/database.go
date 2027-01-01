package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/BoFan_CVWO_Submission/backend/internal/types"
    "github.com/BoFan_CVWO_Submission/backend/internal/env_values"
)
import _ "embed"

//go:embed sql/CVWOSchema.sql
var schema []byte

var conn *pgx.Conn

func Database() {
	var db_context = context.Background()
	var db_url = fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s", 
		env_values.PGUSER, 
		env_values.PGUSER_PASSWORD,
		env_values.HOST,
		env_values.DB_PORT,
		env_values.DB_NAME,
	)
	var err error
	conn, err = pgx.Connect2(db_context, db_url, pgx.ConnectOptions2{})

	if err != nil {
		panic(err)
	}

	_, err = conn.Exec(db_context, string(schema))

	if err != nil {
		panic(err)
	}
}

func DBClose() {
	defer conn.Close(context.Background()) // trigger this on any panic
}

func InsertUser(userdata types.User) ([]byte, error) {
	query := "INSERT INTO users (username, passwd_hash, is_admin, time_reg)	VALUES ($1, $2, $3, $4) RETURNING userid"
	var newUUID []byte
	err := conn.QueryRow(context.Background(), query,
		userdata.Username,
		userdata.Password,
		false,  // Not trusting client data; a new user can never be admin
		userdata.Time_reg,
	).Scan(&newUUID)
	if err != nil{
		return nil, err
	}
	return newUUID, nil
}

func SelectUser(userdata types.User) (types.User, error) {
	query := "SELECT userid, username, is_admin, time_reg FROM users WHERE username=$1"
	var currUser types.User
	err := conn.QueryRow(context.Background(), query, userdata.Username).Scan(
		&currUser.Userid,
		&currUser.Username, 
		&currUser.Is_admin, 
		&currUser.Time_reg,
	)
	
	return currUser, err
}