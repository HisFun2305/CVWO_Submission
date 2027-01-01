package login

import (
	"net/http"
	"fmt"

	"github.com/BoFan_CVWO_Submission/backend/internal/database"
	"github.com/BoFan_CVWO_Submission/backend/internal/auth"
	"github.com/BoFan_CVWO_Submission/backend/internal/types"
	"github.com/go-chi/render"
)

func LoginUser(w http.ResponseWriter, req *http.Request){

	var userdata types.User

	if err := render.Bind(req, &userdata); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	currUser, err := database.SelectUser(userdata)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	render.Status(req, http.StatusCreated)
	var claims = map[string]interface{}{"uuid": currUser.Userid, "is_admin": currUser.Is_admin}
	auth.AddJWTCookie(w, claims)
	render.Render(w, req, &types.User{
		Userid:userdata.Userid,  
		Username: userdata.Username, 
		Time_reg: userdata.Time_reg})
}

func LogoutUser(w http.ResponseWriter, req *http.Request) {

	auth.InvalidateCookie(w)

	render.Render(w, req, &types.Empty{})

}