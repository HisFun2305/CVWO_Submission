package login

import (
	"net/http"

	"github.com/BoFan_CVWO_Submission/backend/internal/auth"
	"github.com/BoFan_CVWO_Submission/backend/internal/database"
	"github.com/BoFan_CVWO_Submission/backend/internal/httperr"
	"github.com/BoFan_CVWO_Submission/backend/internal/user"
	"github.com/go-chi/render"
	"golang.org/x/crypto/bcrypt"
)

func LoginUser(w http.ResponseWriter, req *http.Request){

	var userdata user.User

	if err := render.Bind(req, &userdata); err != nil {
		render.Render(w, req, httperr.ErrInvalidRequest(err))
		return
	}

	// Emits the same HTTP error so nonexistent usernames can't be distinguished
	currUser, err := database.SelectUser(userdata)
	if err != nil {
		render.Render(w, req, httperr.ErrUnauthorized(err))
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(currUser.Password), []byte(userdata.Password)); err != nil {
		render.Render(w, req, httperr.ErrUnauthorized(err))
		return
	}

	render.Status(req, http.StatusOK)
	var claims = map[string]interface{}{"uuid": currUser.Userid, "is_admin": currUser.Is_admin}
	auth.AddJWTCookie(w, claims)
	render.Render(w, req, &user.User{
		Userid:userdata.Userid,  
		Username: userdata.Username, 
		Time_reg: userdata.Time_reg})
}

func LogoutUser(w http.ResponseWriter, req *http.Request) {

	auth.InvalidateCookie(w)

	render.Render(w, req, &user.Empty{})

}