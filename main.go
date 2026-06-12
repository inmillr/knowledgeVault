package main

import (
	"knowledgeVault/handler"
	"knowledgeVault/store"
	"log"
	"net/http"
)

func main() {
	noteStore := store.NewNoteStore()

	noteHandler := &handler.NoteHandler{
		Store: noteStore,
	}

	http.HandleFunc("/notes", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		switch r.Method {

		case http.MethodGet:
			noteHandler.GetNotes(w, r)

		case http.MethodPost:
			noteHandler.CreateNote(w, r)

		default:
			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
		}
	})

	log.Println("Listening on :8080")

	log.Fatal(
		http.ListenAndServe(":8080", nil),
	)
}
