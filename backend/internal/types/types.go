package types

import (
	"net/http"
	"time"
	"golang.org/x/crypto/bcrypt"
)

type User struct{
	Userid string `json:"userid"`
	Username string `json:"username"`
	Password string `json:"password"`
	Time_reg time.Time `json:"time_reg"`
	Is_admin bool `json:"is_admin"`
}

func (u *User) Bind(r *http.Request) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	
	u.Password = string(hash)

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