package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"runtime/debug"
	"strings"

	"github.com/starfederation/datastar-go/datastar"
	"github.com/sumit-poudel/astral/cmd/web/model"
	"github.com/sumit-poudel/astral/internal/db"
	"github.com/sumit-poudel/astral/internal/validator"
)

func (app *application) manualSaveSession(w http.ResponseWriter, r *http.Request) error {
	token, expiry, err := app.sessionManager.Commit(r.Context())
	if err != nil {
		return err
	}
	app.sessionManager.WriteSessionCookie(r.Context(), w, token, expiry)
	return nil
}

func (app *application) clientError(w http.ResponseWriter, code int) {
	http.Error(w, http.StatusText(code), code)
}

func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, context.Canceled) {
		app.logger.Info("request canceled by client", "err", err)
		return
	}
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
		trace  = string(debug.Stack())
	)
	app.logger.Error(err.Error(), "URL", uri, "method", method, "trace", trace)
	app.clientError(w, http.StatusInternalServerError)
}

func (app *application) decodeForm(r *http.Request, dest any) (err error) {
	if err := r.ParseForm(); err != nil {
		return err
	}
	if err := app.formDecoder.Decode(dest, r.PostForm); err != nil {
		return err
	}
	return nil
}

func (app *application) decodeMultipartForm(w http.ResponseWriter, r *http.Request, dest any) (err error) {
	if r.ContentLength > validator.MAX_FORM_SIZE {
		return &http.MaxBytesError{Limit: validator.MAX_FORM_SIZE}
	}
	r.Body = http.MaxBytesReader(w, r.Body, validator.MAX_FORM_SIZE)
	if err := r.ParseMultipartForm(validator.MAX_FORM_SIZE); err != nil {
		return err
	}
	if err := app.formDecoder.Decode(dest, r.PostForm); err != nil {
		return err
	}
	return nil
}

func (app *application) patchFieldErrors(w http.ResponseWriter, r *http.Request, fieldErrors map[string]string) {
	errData, err := json.Marshal(fieldErrors)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	sse := datastar.NewSSE(w, r)
	if err := sse.PatchSignals(errData); err != nil {
		app.logger.Error("failed to patch field errors", "err", err)
	}
}

func (app *application) newTemplateData(r *http.Request) model.TemplateData {
	user := db.FetchUserRow{
		Uid:    0,
		Name:   "guest",
		Handle: "guest",
	}
	if v, ok := r.Context().Value(userIdContextKey).(int32); ok {
		user.Uid = v
	}
	if v, ok := r.Context().Value(userNameContextKey).(string); ok {
		user.Name = v
	}
	if v, ok := r.Context().Value(userHandelContextKey).(string); ok {
		user.Handle = v
	}

	if app.isAuthenticated(r) {
		return model.TemplateData{
			User:            user,
			UserProfile:     db.GetPublicProfileRow{},
			Products:        []db.GetProductsRow{},
			Product:         db.GetProductRow{},
			IsAuthenticated: true,
			DMSidebar:       []db.GetDMSidebarRow{},
		}
	}
	return model.TemplateData{
		User:            user,
		IsAuthenticated: false,
	}
}

func (app *application) isAuthenticated(r *http.Request) bool {
	isAuthenticated, ok := r.Context().Value(isAuthenticatedContextKey).(bool)
	if !ok {
		return false
	}
	return isAuthenticated
}

func (app *application) parseFileName(fileName string) string {
	trimmed := strings.TrimSpace(fileName)
	return strings.ReplaceAll(trimmed, " ", "_")
}

func extFor(ct string) string {
	switch ct {
	case "image/png":
		return ".png"
	case "image/jpeg", "image/jpg":
		return ".jpg"
	default:
		return ""
	}
}

func (app *application) trimString(str string) string {
	return strings.TrimSpace(str)
}

func roomKey(a, b int32) string {
	if a > b {
		a, b = b, a
	}
	return base64.URLEncoding.EncodeToString(fmt.Appendf(nil, "%d:%d", a, b))
}

func serverOriginPatterns() ([]string, error) {
	serverURL := strings.TrimSpace(os.Getenv("SERVER_URL"))
	if serverURL == "" {
		return nil, nil
	}
	u, err := url.Parse(serverURL)
	if err != nil {
		return nil, err
	}
	if u.Host == "" {
		return nil, fmt.Errorf("SERVER_URL has no host: %q", serverURL)
	}
	return []string{u.Host}, nil
}
