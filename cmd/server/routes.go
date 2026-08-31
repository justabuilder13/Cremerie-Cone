package main

import (
	"net/http"
)

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()

	static := http.FileServer(http.Dir("static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", static))

	mux.HandleFunc("GET /{$}", a.handleHome)
	mux.HandleFunc("GET /register", a.handleRegister)
	mux.HandleFunc("POST /register", a.handleRegisterPost)
	mux.HandleFunc("GET /login", a.handleLogin)
	mux.HandleFunc("POST /login", a.handleLoginPost)
	mux.HandleFunc("GET /shops/{id}", a.handleShopDetail)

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
