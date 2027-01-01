package register

import (
	"net/http"
	"fmt"

	"github.com/BoFan_CVWO_Submission/backend/internal/database"
	"github.com/BoFan_CVWO_Submission/backend/internal/auth"
	"github.com/BoFan_CVWO_Submission/backend/internal/types"
	"github.com/go-chi/render"
)

func RegisterUser(w http.ResponseWriter, req *http.Request){
	var userdata types.User

	if err := render.Bind(req, &userdata); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	newUUID, err := database.InsertUser(userdata)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	render.Status(req, http.StatusCreated)
	// Not trusting client data; a new user can never be admin
	var claims = map[string]interface{}{"uuid": string(newUUID), "is_admin": false}
	auth.AddJWTCookie(w, req, claims)
	render.Render(w, req, &types.User{
		Userid:userdata.Userid,  
		Username: userdata.Username, 
		Time_reg: userdata.Time_reg})
}