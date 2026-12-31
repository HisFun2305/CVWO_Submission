package main

import (
    "net/http"

    "github.com/BoFan_CVWO_Submission/backend/internal/router"
    "github.com/BoFan_CVWO_Submission/backend/internal/auth"
    "github.com/BoFan_CVWO_Submission/backend/internal/database"
    "github.com/BoFan_CVWO_Submission/backend/internal/env_values"
)

func main() {
    env_values.LoadEnvs()
    auth.Init()
    r := router.Setup()
    database.Database()
    defer database.DBClose()

    http.ListenAndServe(":8080", r)
}
