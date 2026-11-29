package main

import "net/http"

type contextKey string

const isAuthenticatedContextKey = contextKey("isAuthenticated")

func (a *App) authenticatedUserID(r *http.Request) int64 {
	return a.session.GetInt64(r.Context(), authenticatedUserIDSessionKey)
}

func (a *App) isAuthenticated(r *http.Request) bool {
	isAuthenticated, ok := r.Context().Value(isAuthenticatedContextKey).(bool)
	if !ok {
		return false
	}

	return isAuthenticated
}
