package postdat

import (
	"net/http"
)

type PostData struct {
	Title string `json:"title"`
	Author string `json:"author"`
	Body string `json:"body"`
}

// pre-proccessing of recieved data. Decode in render.Bind() already 
// settles decoding into the custom struct
func (p *PostData) Bind(r *http.Request) error {
	return nil
}

// pre-proccessing of data to be sent
func (p *PostData) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}