package makepost

import (
	"net/http"

	"github.com/BoFan_CVWO_Submission/backend/internal/httperr"
	"github.com/BoFan_CVWO_Submission/backend/internal/postdat"
	"github.com/go-chi/render"
)


func MakePost(w http.ResponseWriter, req *http.Request) {
	var postdata postdat.PostData
	
	if err := render.Bind(req, &postdata); err != nil {
		render.Render(w, req, httperr.ErrInvalidRequest(err))
		return
	}

	// db update code eventually goes here

	render.Status(req, http.StatusCreated)
	render.Render(w, req, NewPostResponse(&postdata))
}

func NewPostResponse(post *postdat.PostData) *postdat.PostData {
	resp := postdat.PostData{Title: post.Title, Author: post.Author, Body: post.Body}

	return &resp
}