package auth

import (
	"fmt"
	"net/http"
	"time"

	"github.com/BoFan_CVWO_Submission/backend/internal/env_values"
	"github.com/go-chi/jwtauth/v5"
)

var TokenAuth *jwtauth.JWTAuth

const IsAuthHeader = "Is-Auth"
const ErrorHeader = "Error-Out"

func Init() {
	TokenAuth = jwtauth.New("HS256", []byte(env_values.SECRET_KEY), nil)
}

// Seek, verify and validate JWT tokens
func Verifier() func(http.Handler) http.Handler {
	return jwtauth.Verifier(TokenAuth)
}

// Handle valid / invalid tokens.
func Authenticator() func(http.Handler) http.Handler{
	return jwtauth.Authenticator(TokenAuth)
}

// Checks for valid user authentication and updates 
// the Is-Auth and Error-Out http headers accordingly.
func CheckAuth() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		hfn := func(w http.ResponseWriter, r *http.Request) { 
			token, claims, err := jwtauth.FromContext(r.Context())

			if err != nil {
				errorString := fmt.Sprintf(
					"Status code %d error %s", 
					http.StatusUnauthorized, 
					err.Error())
				setError(errorString, w)
				setIsAuth(false, w)
				InvalidateCookie(w)

			} else if token == nil {
				errorString := fmt.Sprintf(
					"Status code %d error %s", 
					http.StatusUnauthorized, 
					http.StatusText(http.StatusUnauthorized))
				setError(errorString, w)
				setIsAuth(false, w)
				InvalidateCookie(w)

			} else {
				AddJWTCookie(w, claims)
				setIsAuth(true, w)
			}

			// Token authentication is set, pass it through
			next.ServeHTTP(w, r)
		}
		return http.HandlerFunc(hfn)
	}
}

func setIsAuth(isauth bool, w http.ResponseWriter) {
	isAuthValue := "false"
	if isauth {
		isAuthValue = "true"
	}
	w.Header().Set(IsAuthHeader, isAuthValue)
}

func setError(err string, w http.ResponseWriter){
	w.Header().Set(ErrorHeader, err)
}

func AddJWTCookie(w http.ResponseWriter, claims map[string]interface{}) {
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

func InvalidateCookie(w http.ResponseWriter) {
	authCookie := &http.Cookie{
		Name: "jwt",
		Value: "",
		MaxAge: 0,
		Path: "/",
	}

	if err := authCookie.Valid(); (err != nil) {
		fmt.Println(err.Error())
	}

	http.SetCookie(w, authCookie)
}