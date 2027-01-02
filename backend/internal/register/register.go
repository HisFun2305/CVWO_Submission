package register

import (
	"errors"
	"net/http"

	"github.com/BoFan_CVWO_Submission/backend/internal/auth"
	"github.com/BoFan_CVWO_Submission/backend/internal/database"
	"github.com/BoFan_CVWO_Submission/backend/internal/httperr"
	"github.com/BoFan_CVWO_Submission/backend/internal/user"
	"github.com/go-chi/render"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

func RegisterUser(w http.ResponseWriter, req *http.Request){
	var userdata user.User

	if err := render.Bind(req, &userdata); err != nil {
		render.Render(w, req, httperr.ErrInvalidRequest(err))
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(userdata.Password), bcrypt.DefaultCost)
	if err != nil {
		render.Render(w, req, httperr.ErrInternalServerError(err))
		return
	}
	
	userdata.Password = string(hash)

	newUUID, err := database.InsertUser(userdata)
	if err != nil {
		// Handle SQLSTATE 23505 (User already exists) error
		var sqlerr *pgconn.PgError
		if errors.As(err, &sqlerr) {
			if  sqlerr.Code == "23505" {
				render.Render(w, req, httperr.ErrConflict(sqlerr))
				return
			} else {
				render.Render(w, req, httperr.ErrInvalidRequest(sqlerr))
				return
			}
		}
		
		render.Render(w, req, httperr.ErrInvalidRequest(err))
		return
	}

	render.Status(req, http.StatusCreated)
	// Not trusting client data; a new user can never be admin
	var claims = map[string]interface{}{"uuid": string(newUUID), "is_admin": false}
	auth.AddJWTCookie(w, claims)
	render.Render(w, req, &user.User{
		Userid:userdata.Userid,  
		Username: userdata.Username, 
		Time_reg: userdata.Time_reg})
}