package main

import (
	"net/http"

	"github.com/justinas/alice"
	"github.com/sumit-poudel/astral/views"
)

func (app *application) router() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServer(http.FS(views.Files)))
	mux.HandleFunc("QUERY /suggestions", app.getSuggestions)

	dynamic := alice.New(app.sessionManager.LoadAndSave, app.authenticate)

	mux.Handle("GET /{$}", dynamic.ThenFunc(app.getIndex))
	mux.Handle("GET /{handel}", dynamic.ThenFunc(app.profile))
	mux.Handle("GET /p/{handle}", dynamic.ThenFunc(app.getProducts))
	mux.Handle("GET /product/{id}", dynamic.ThenFunc(app.getProduct))
	mux.Handle("GET /login", dynamic.ThenFunc(app.getLogin))
	mux.Handle("POST /login", dynamic.ThenFunc(app.postLogin))
	mux.Handle("GET /signup", dynamic.ThenFunc(app.getSignup))
	mux.Handle("POST /signup", dynamic.ThenFunc(app.postSignup))

	protected := dynamic.Append(app.requireAuthentication)
	mux.Handle("POST /logout", protected.ThenFunc(app.logOut))
	mux.Handle("GET /ws", protected.ThenFunc(app.ws))
	mux.Handle("GET /direct/inbox", protected.ThenFunc(app.getInbox))
	mux.Handle("GET /direct/room", protected.ThenFunc(app.getRoom))
	mux.Handle("GET /account/edit", protected.ThenFunc(app.getEditProfile))
	mux.Handle("POST /account/edit", protected.ThenFunc(app.postEditProfile))
	mux.Handle("GET /upload", protected.ThenFunc(app.getUpload))
	mux.Handle("POST /upload", protected.ThenFunc(app.postUpload))

	// wildcard fallback: anything not matched above is a 404
	mux.Handle("/", dynamic.ThenFunc(app.notFound))

	return mux
}
