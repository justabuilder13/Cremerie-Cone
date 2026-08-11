package main

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path"
	"time"

	"cone/internal/models"
)

type templateData struct {
	User            models.User
	Shop            models.Shop
	Shops           []models.Shop
	Reviews         []models.Review
	Categories      []models.Category
	Provinces       []models.Province
	Cities          []models.City
	Form            any
	Flash           string
	IsAuthenticated bool
	IsFavorite      bool
	CanEdit         bool
	CanReview       bool
}

func (a *App) render(w http.ResponseWriter, status int, page string, data templateData) {
	ts := a.newTemplate(page)
	buf := new(bytes.Buffer)

	err := ts.ExecuteTemplate(buf, "base", data)
	if err != nil {
		panic(fmt.Errorf("execute template %s: %w", page, err))
	}

	w.WriteHeader(status)

	buf.WriteTo(w)
}

func (a *App) newTemplateData(r *http.Request) templateData {
	return templateData{
		Flash:           a.session.PopString(r.Context(), flashSessionKey),
		IsAuthenticated: a.isAuthenticated(r),
	}
}

func humanDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}

	return t.UTC().Format("02 Jan 2006 at 15:04")
}

var functions = template.FuncMap{
	"humanDate": humanDate,
}

func (a *App) newTemplate(page string) *template.Template {
	patterns := []string{
		"base.gotmpl",
		"partials/*.gotmpl",
		path.Join("pages", page),
	}

	ts, err := template.New(page).Funcs(functions).ParseFS(os.DirFS(a.templateDir), patterns...)
	if err != nil {
		panic(fmt.Errorf("parse template %s: %w", page, err))
	}

	return ts
}
