// Package web sirve la página de chat con la IA.
package web

import (
	"embed"
	"encoding/json"
	"html/template"
	"net/http"
	"strings"

	"github.com/samuelcatalanz123/chat-ia-go/internal/ia"
)

//go:embed templates/*.html static/*
var files embed.FS

// Handler sirve la web del chat.
type Handler struct {
	tmpl *template.Template
}

// New crea el Handler con sus plantillas.
func New() (*Handler, error) {
	tmpl, err := template.ParseFS(files, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Handler{tmpl: tmpl}, nil
}

// Routes monta las rutas.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(files))
	mux.HandleFunc("GET /{$}", h.home)
	mux.HandleFunc("POST /ask", h.ask)
	return mux
}

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	if err := h.tmpl.ExecuteTemplate(w, "index.html", nil); err != nil {
		http.Error(w, "error del servidor", http.StatusInternalServerError)
	}
}

// askReq es lo que envía la página (la pregunta del usuario).
type askReq struct {
	Prompt string `json:"prompt"`
}

// askResp es lo que devolvemos a la página (la respuesta de la IA, o un error).
type askResp struct {
	Response string `json:"response,omitempty"`
	Error    string `json:"error,omitempty"`
}

func (h *Handler) ask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req askReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Prompt) == "" {
		_ = json.NewEncoder(w).Encode(askResp{Error: "Escribe una pregunta."})
		return
	}

	texto, err := ia.Ask(req.Prompt)
	if err != nil {
		_ = json.NewEncoder(w).Encode(askResp{Error: "No pude hablar con la IA. ¿Está encendida Ollama?"})
		return
	}
	_ = json.NewEncoder(w).Encode(askResp{Response: texto})
}
