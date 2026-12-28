package api

import (
	"database/sql"
	"net/http"

	"github.com/sashabaranov/go-openai"
)

func RegisterRoutes(db *sql.DB, client *openai.Client) {

	h := &Handlers{
		db:     db,
		client: client,
	}

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/notes", h.createNotesHandler)
}
