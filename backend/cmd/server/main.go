package main

import (
    "net/http"

    "github.com/BoFan_CVWO_Submission/backend/internal/router"
)

func main() {
    r := router.Setup()

    http.ListenAndServe(":8080", r)
}
