package makepost

import (
	"net/http"

	"github.com/go-chi/render"
)

// To-Do: error types

// TO-DO: move this to the types file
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

func MakePost(w http.ResponseWriter, req *http.Request) {
	var postdata PostData
	
	if err := render.Bind(req, &postdata); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	// db update code eventually goes here

	render.Status(req, http.StatusCreated)
	render.Render(w, req, NewPostResponse(&postdata))
}

func NewPostResponse(post *PostData) *PostData {
	resp := PostData{Title: post.Title, Author: post.Author, Body: post.Body}

	return &resp
}