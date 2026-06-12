package store

import "knowledgeVault/model"

type NoteStore struct {
	notes  []model.Note
	nextID int
}
