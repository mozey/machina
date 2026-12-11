package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// CustomLesson is a user-created lesson, as persisted in the custom_lessons
// table. CreatedAt and UpdatedAt are Unix milliseconds.
type CustomLesson struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Text      string `json:"text"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

// newCustomLessonID returns an unused-looking id for a new custom lesson: a
// "custom-" prefix followed by 16 random bytes, hex-encoded. The prefix keeps
// the ids visually distinguishable from the built-in kebab-case ids.
func newCustomLessonID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate lesson id: %w", err)
	}
	return "custom-" + hex.EncodeToString(buf), nil
}

// CustomLessons returns all custom lessons, oldest first. Custom lessons have
// no teaching order, so created_at is the natural stable sort.
func (s *Store) CustomLessons() ([]CustomLesson, error) {
	rows, err := s.db.Query(
		`SELECT id, title, text, created_at, updated_at FROM custom_lessons ORDER BY created_at ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []CustomLesson{}
	for rows.Next() {
		var l CustomLesson
		if err := rows.Scan(&l.ID, &l.Title, &l.Text, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// SaveCustomLesson creates a custom lesson when id is empty (generating an
// id and both timestamps) or updates the lesson with that id (keeping its
// created_at; erroring if the id does not exist).
func (s *Store) SaveCustomLesson(id, title, text string) (CustomLesson, error) {
	now := time.Now().UnixMilli()

	if id == "" {
		id, err := newCustomLessonID()
		if err != nil {
			return CustomLesson{}, err
		}
		if _, err := s.db.Exec(
			`INSERT INTO custom_lessons (id, title, text, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
			id, title, text, now, now,
		); err != nil {
			return CustomLesson{}, fmt.Errorf("insert custom lesson: %w", err)
		}
		return CustomLesson{ID: id, Title: title, Text: text, CreatedAt: now, UpdatedAt: now}, nil
	}

	res, err := s.db.Exec(
		`UPDATE custom_lessons SET title = ?, text = ?, updated_at = ? WHERE id = ?`,
		title, text, now, id,
	)
	if err != nil {
		return CustomLesson{}, fmt.Errorf("update custom lesson: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return CustomLesson{}, fmt.Errorf("check update: %w", err)
	}
	if n == 0 {
		return CustomLesson{}, fmt.Errorf("save custom lesson: no lesson with id %q", id)
	}

	var created int64
	if err := s.db.QueryRow(
		`SELECT created_at FROM custom_lessons WHERE id = ?`, id,
	).Scan(&created); err != nil {
		return CustomLesson{}, fmt.Errorf("read custom lesson: %w", err)
	}
	return CustomLesson{ID: id, Title: title, Text: text, CreatedAt: created, UpdatedAt: now}, nil
}

// DeleteCustomLesson removes the custom lesson with the given id; erroring if
// it does not exist. Result rows are kept: they are history.
func (s *Store) DeleteCustomLesson(id string) error {
	res, err := s.db.Exec(`DELETE FROM custom_lessons WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete custom lesson: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check delete: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("delete custom lesson: no lesson with id %q", id)
	}
	return nil
}
