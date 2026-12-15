package main

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func guestContext(ctx context.Context) context.Context {
	ctx = context.WithValue(ctx, isAuthenticatedContextKey, false)
	ctx = context.WithValue(ctx, userIdContextKey, int32(0))
	ctx = context.WithValue(ctx, userHandelContextKey, "guest")
	ctx = context.WithValue(ctx, userNameContextKey, "guest")
	return ctx
}

func (app *application) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := app.sessionManager.GetInt32(r.Context(), "authenticatedUserID")
		if id == 0 {
			r = r.WithContext(guestContext(r.Context()))
			next.ServeHTTP(w, r)
			return
		}

		user, err := app.queries.FetchUser(r.Context(), id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				r = r.WithContext(guestContext(r.Context()))
				next.ServeHTTP(w, r)
				return
			}
			app.serverError(w, r, err)
			return
		}
		ctx := context.WithValue(r.Context(), isAuthenticatedContextKey, true)
		ctx = context.WithValue(ctx, userIdContextKey, id)
		ctx = context.WithValue(ctx, userHandelContextKey, user.Handle)
		ctx = context.WithValue(ctx, userNameContextKey, user.Name)
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

func (app *application) requireAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !app.isAuthenticated(r) {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}
