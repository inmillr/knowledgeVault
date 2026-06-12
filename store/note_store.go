package store

import "knowledgeVault/model"

type NoteStore struct {
	notes  []model.Note
	nextID int
}

func NewNoteStore() *NoteStore {
	return &NoteStore{
		notes:  []model.Note{},
		nextID: 1,
	}
}

func (s *NoteStore) Create(
	title string,
	category string,
	content string,
) model.Note {
	note := model.Note{
		ID:       s.nextID,
		Title:    title,
		Category: category,
		Content:  content,
	}

	s.notes = append(s.notes, note)
	s.nextID++

	return note
}

func (s *NoteStore) List() []model.Note {
	return s.notes
}
