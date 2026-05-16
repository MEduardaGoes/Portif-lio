package web

import (
	"html/template"
	"net/http"
)

type Handler struct {
	templates *template.Template
}

func NewHandler() (*Handler, error) {
	templates, err := template.ParseFiles(
		"web/templates/base.html",
		"web/templates/home.html",
	)
	if err != nil {
		return nil, err
	}

	return &Handler{templates: templates}, nil
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates.ExecuteTemplate(w, "base.html", nil); err != nil {
		http.Error(w, "Erro ao renderizar a pagina", http.StatusInternalServerError)
	}
}
