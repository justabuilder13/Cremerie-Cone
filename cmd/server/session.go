package main

import (
	"context"
	"fmt"
)

const (
	authenticatedUserIDSessionKey = "authenticatedUserID"
	flashSessionKey               = "flash"
)

func (a *App) flash(ctx context.Context, message string) {
	a.session.Put(ctx, flashSessionKey, message)
}

func (a *App) login(ctx context.Context, userID int64) {
	if err := a.session.RenewToken(ctx); err != nil {
		panic(fmt.Errorf("renew session token: %w", err))
	}

	a.session.Put(ctx, authenticatedUserIDSessionKey, userID)
}

func (a *App) logout(ctx context.Context) {
	if err := a.session.Destroy(ctx); err != nil {
		panic(fmt.Errorf("destroy session: %w", err))
	}
}
