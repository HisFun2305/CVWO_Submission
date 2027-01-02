package user

import (
	"net/http"
	"time"
)

type User struct{
	Userid string `json:"userid"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
	Time_reg time.Time `json:"time_reg"`
	Is_admin bool `json:"is_admin"`
}

func (u *User) Bind(r *http.Request) error {

	if u.Time_reg.IsZero(){
		u.Time_reg = time.Now()
	}

	return nil
}

func (u *User) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

type Empty struct{}

func (e *Empty) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}