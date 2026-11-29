package main

import (
	"net/http"
)

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	docs := http.FileServer(http.Dir("cmd/server/docs"))

	mux.Handle(
		"GET /api/docs/",
		http.StripPrefix("/api/docs/", docs),
	)

	mux.HandleFunc("GET /api/docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/api/docs/", http.StatusMovedPermanently)
	})

	mux.HandleFunc("GET /api/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "cmd/server/docs/openapi.json")
	})

	static := http.FileServer(http.Dir("static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", static))

	mux.HandleFunc("GET /{$}", a.handleHome)
	mux.HandleFunc("GET /api/shops", a.handleShopsAPI)
	mux.HandleFunc("GET /register", a.handleRegister)
	mux.HandleFunc("POST /register", a.handleRegisterPost)
	mux.HandleFunc("GET /login", a.handleLogin)
	mux.HandleFunc("POST /login", a.handleLoginPost)
	mux.HandleFunc("GET /shops/{id}", a.handleShopDetail)
	mux.HandleFunc("POST /api/cities", a.handleCitiesAPI)
	mux.HandleFunc("POST /api/account/password/validate", a.handlePasswordValidateAPI)

	mux.Handle("GET /shops/owned", a.requireAuthentication(http.HandlerFunc(a.handleOwnedShops)))
	mux.Handle("GET /shops/favorites", a.requireAuthentication(http.HandlerFunc(a.handleFavoriteShops)))
	mux.Handle("POST /shops/{id}/favorites", a.requireAuthentication(http.HandlerFunc(a.handleFavoriteCreatePost)))
	mux.Handle("POST /shops/{id}/favorites/delete", a.requireAuthentication(http.HandlerFunc(a.handleFavoriteDeletePost)))
	mux.Handle("GET /shops/create", a.requireAuthentication(http.HandlerFunc(a.handleShopCreate)))
	mux.Handle("POST /shops/create", a.requireAuthentication(http.HandlerFunc(a.handleShopCreatePost)))
	mux.Handle("GET /shops/{id}/edit", a.requireAuthentication(http.HandlerFunc(a.handleShopEdit)))
	mux.Handle("POST /shops/{id}/edit", a.requireAuthentication(http.HandlerFunc(a.handleShopEditPost)))
	mux.Handle("POST /shops/{id}/delete", a.requireAuthentication(http.HandlerFunc(a.handleShopDeletePost)))
	mux.Handle("GET /shops/{id}/reviews/create", a.requireAuthentication(http.HandlerFunc(a.handleReviewCreate)))
	mux.Handle("POST /shops/{id}/reviews", a.requireAuthentication(http.HandlerFunc(a.handleReviewCreatePost)))

	mux.Handle("GET /user", a.requireAuthentication(http.HandlerFunc(a.handleUserDetail)))
	mux.Handle("GET /user/edit", a.requireAuthentication(http.HandlerFunc(a.handleUserEdit)))
	mux.Handle("POST /user/edit", a.requireAuthentication(http.HandlerFunc(a.handleUserEditPost)))
	mux.Handle("GET /user/password", a.requireAuthentication(http.HandlerFunc(a.handleUserPassword)))
	mux.Handle("POST /user/password", a.requireAuthentication(http.HandlerFunc(a.handleUserPasswordPost)))
	mux.Handle("GET /user/delete", a.requireAuthentication(http.HandlerFunc(a.handleUserDelete)))
	mux.Handle("POST /user/delete", a.requireAuthentication(http.HandlerFunc(a.handleUserDeletePost)))
	mux.Handle("POST /logout", a.requireAuthentication(http.HandlerFunc(a.handleLogoutPost)))

	handler := a.session.LoadAndSave(a.authenticate(mux))
	handler = commonHeaders(handler)
	handler = a.logRequest(handler)

	return a.recoverPanic(handler)
}
