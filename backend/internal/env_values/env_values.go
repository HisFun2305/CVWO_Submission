package env_values

import (
	"os"

	"github.com/joho/godotenv"
)

var PGUSER, PGUSER_PASSWORD, HOST, DB_PORT, DB_NAME, SECRET_KEY string

func LoadEnvs() {

	err := godotenv.Load("../../../.env")
	if err != nil {
		panic(err)
	}

	PGUSER, PGUSER_PASSWORD, HOST, DB_PORT, DB_NAME, SECRET_KEY =
	os.Getenv("PGUSER"), 
	os.Getenv("PGUSER_PASSWORD"),
	os.Getenv("HOST"),
	os.Getenv("DB_PORT"),
	os.Getenv("DB_NAME"),
	os.Getenv("SECRET_KEY")

}