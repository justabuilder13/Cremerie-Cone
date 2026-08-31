package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"cone/internal/database"
	"cone/internal/models"

	"github.com/alexedwards/scs/v2"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	db, err := database.Open("file:db.sqlite?_pragma=foreign_keys(1)")
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer db.Close()

	sessionManager := scs.New()
	sessionManager.Lifetime = 12 * time.Hour

	server := newServer(logger, &models.UserModel{DB: db}, &models.ShopModel{DB: db}, "templates", sessionManager)

	fmt.Println("Open http://localhost" + server.Addr + " in your browser")
	logger.Info("starting server", "addr", server.Addr)

	err = server.ListenAndServe()
	logger.Error(err.Error())
	os.Exit(1)
}
