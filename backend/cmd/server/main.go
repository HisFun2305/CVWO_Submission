package main

import (
    "net/http"

    "github.com/BoFan_CVWO_Submission/backend/internal/router"
    "github.com/BoFan_CVWO_Submission/backend/internal/database"
)

func main() {
    r := router.Setup()
    database.Database()

    http.ListenAndServe(":8080", r)
}
