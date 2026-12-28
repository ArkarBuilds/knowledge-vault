package database

import (
	"database/sql"

	"knowledge-vault/internal/models"

	"github.com/pgvector/pgvector-go"
)

func InsertItem(db *sql.DB, title string, content string, embedding []float32) (int, error) {
	query := `
        INSERT INTO knowledge_items (title, content, embedding)
        VALUES ($1, $2, $3)
        RETURNING id;
    `

	var id int

	err := db.QueryRow(
		query,
		title,
		content,
		pgvector.NewVector(embedding),
	).Scan(&id)

	if err != nil {
		return 0, err
	}

	return id, nil
}

func SemanticSearch(db *sql.DB, queryembedding []float32) ([]models.Notes, error) {

	query := `
        SELECT id, title, content 
        FROM knowledge_items 
        ORDER BY embedding <=> $1 ASC
        LIMIT 3;
    `

	rows, err := db.Query(
		query,
		pgvector.NewVector(queryembedding),
	)

	if err != nil {
		return nil, err
	}	 

	defer rows.Close()

	var notes []models.Notes

	for rows.Next() {
		var note models.Notes
		if err := rows.Scan(&note.ID, &note.Title, &note.Content); err != nil {
			return notes, err
		}
		notes = append(notes, note)
	}

	if err = rows.Err(); err != nil {
		return notes, err
	}
	return notes, nil
}
