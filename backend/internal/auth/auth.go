package auth

import (
	"fmt"
	"net/http"
	"time"

	"github.com/BoFan_CVWO_Submission/backend/internal/env_values"
	"github.com/go-chi/jwtauth/v5"
)

var TokenAuth *jwtauth.JWTAuth

func Init() {
	TokenAuth = jwtauth.New("HS256", []byte(env_values.SECRET_KEY), nil)
}

func Verifier() func(http.Handler) http.Handler {
	return jwtauth.Verifier(TokenAuth)
}

func Authenticator() func(http.Handler) http.Handler{
	return jwtauth.Authenticator(TokenAuth)
}

func AddJWTCookie(w http.ResponseWriter, req *http.Request, claims map[string]interface{}) {
	jwtauth.SetIssuedNow(claims)
	jwtauth.SetExpiryIn(claims, 24 * time.Hour)
	_, signed, _ := TokenAuth.Encode(claims)

	day := int((24*time.Hour).Seconds())

	authCookie := &http.Cookie{
		Name: "jwt",
		Value: signed,
		MaxAge: day,
		Path: "/",
	}

	if err := authCookie.Valid(); (err != nil) {
		fmt.Println(err.Error())
	}

	http.SetCookie(w, authCookie)
}