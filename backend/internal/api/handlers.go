package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	
	"github.com/sashabaranov/go-openai"
)

type Handlers struct {
	db *sql.DB
	client *openai.Client 
}

type CreateNoteRequest struct {
    Title   string `json:"title"`
    Content string `json:"content"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {

	w.WriteHeader(http.StatusOK)

	w.Write([]byte("Server is running!"))
}

func (h *Handlers) createNotesHandler(w http.ResponseWriter, r *http.Request) {

	var req CreateNoteRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
}

func (h *Handlers) getNotesHandler(w http.ResponseWriter, r *http.Request) {

	
}
