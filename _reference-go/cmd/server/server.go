package main

import (
	"log/slog"
	"net/http"
	"time"

	"cone/internal/models"

	"github.com/alexedwards/scs/v2"
	"github.com/go-playground/form/v4"
)

type App struct {
	logger      *slog.Logger
	users       *models.UserModel
	shops       *models.ShopModel
	formDecoder *form.Decoder
	session     *scs.SessionManager
	templateDir string
}

func newServer(logger *slog.Logger, users *models.UserModel, shops *models.ShopModel, templateDir string, session *scs.SessionManager) *http.Server {
	h := &App{
		logger:      logger,
		users:       users,
		shops:       shops,
		formDecoder: form.NewDecoder(),
		session:     session,
		templateDir: templateDir,
	}

	return &http.Server{
		Addr:         ":3000",
		Handler:      h.routes(),
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
}
