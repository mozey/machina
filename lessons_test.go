package main

import (
	"strings"
	"testing"
)

func TestCustomLessonsReturnsEmptyNonNilSliceOnFreshDatabase(t *testing.T) {
	store := openTestStore(t)

	got, err := store.CustomLessons()
	if err != nil {
		t.Fatalf("CustomLessons: %v", err)
	}
	if got == nil {
		t.Fatal("CustomLessons = nil, want an empty non-nil slice")
	}
	if len(got) != 0 {
		t.Errorf("len = %d, want 0", len(got))
	}
}

func TestSaveCustomLessonWithEmptyIDCreatesRow(t *testing.T) {
	store := openTestStore(t)

	created, err := store.SaveCustomLesson("", "My lesson", "hello world")
	if err != nil {
		t.Fatalf("SaveCustomLesson: %v", err)
	}
	if !strings.HasPrefix(created.ID, "custom-") {
		t.Errorf("ID = %q, want the custom- prefix", created.ID)
	}
	if created.Title != "My lesson" || created.Text != "hello world" {
		t.Errorf("title/text = %q/%q, want the saved values", created.Title, created.Text)
	}
	if created.CreatedAt == 0 || created.UpdatedAt == 0 {
		t.Errorf("CreatedAt = %d, UpdatedAt = %d, want non-zero", created.CreatedAt, created.UpdatedAt)
	}
	if created.CreatedAt != created.UpdatedAt {
		t.Errorf("CreatedAt %d != UpdatedAt %d on create, want them equal", created.CreatedAt, created.UpdatedAt)
	}

	got, err := store.CustomLessons()
	if err != nil {
		t.Fatalf("CustomLessons: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d, want 1", len(got))
	}
	if got[0] != created {
		t.Errorf("row = %+v, want the returned lesson %+v", got[0], created)
	}
}

func TestCustomLessonsReturnsSavedLessonsInCreationOrder(t *testing.T) {
	store := openTestStore(t)

	first, err := store.SaveCustomLesson("", "First", "aaa")
	if err != nil {
		t.Fatalf("SaveCustomLesson: %v", err)
	}
	second, err := store.SaveCustomLesson("", "Second", "bbb")
	if err != nil {
		t.Fatalf("SaveCustomLesson: %v", err)
	}

	got, err := store.CustomLessons()
	if err != nil {
		t.Fatalf("CustomLessons: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].ID != first.ID || got[1].ID != second.ID {
		t.Errorf("order = [%s, %s], want [%s, %s]", got[0].ID, got[1].ID, first.ID, second.ID)
	}
}

func TestSaveCustomLessonWithExistingIDUpdatesWithoutDuplicate(t *testing.T) {
	store := openTestStore(t)

	created, err := store.SaveCustomLesson("", "Before", "old text")
	if err != nil {
		t.Fatalf("SaveCustomLesson: %v", err)
	}

	updated, err := store.SaveCustomLesson(created.ID, "After", "new text")
	if err != nil {
		t.Fatalf("SaveCustomLesson(update): %v", err)
	}
	if updated.ID != created.ID {
		t.Errorf("ID = %q, want %q", updated.ID, created.ID)
	}
	if updated.Title != "After" || updated.Text != "new text" {
		t.Errorf("title/text = %q/%q, want the updated values", updated.Title, updated.Text)
	}
	if updated.CreatedAt != created.CreatedAt {
		t.Errorf("CreatedAt = %d, want %d (unchanged)", updated.CreatedAt, created.CreatedAt)
	}
	if updated.UpdatedAt < created.UpdatedAt {
		t.Errorf("UpdatedAt = %d, want >= %d", updated.UpdatedAt, created.UpdatedAt)
	}

	got, err := store.CustomLessons()
	if err != nil {
		t.Fatalf("CustomLessons: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d, want 1 (no duplicate row)", len(got))
	}
	if got[0].Title != "After" || got[0].Text != "new text" {
		t.Errorf("row = %q/%q, want the updated values", got[0].Title, got[0].Text)
	}
}

func TestSaveCustomLessonWithUnknownIDReturnsError(t *testing.T) {
	store := openTestStore(t)

	if _, err := store.SaveCustomLesson("custom-nonexistent", "T", "x"); err == nil {
		t.Fatal("SaveCustomLesson with an unknown id = nil error, want an error")
	}
}

func TestDeleteCustomLessonRemovesRow(t *testing.T) {
	store := openTestStore(t)

	created, err := store.SaveCustomLesson("", "Doomed", "text")
	if err != nil {
		t.Fatalf("SaveCustomLesson: %v", err)
	}

	if err := store.DeleteCustomLesson(created.ID); err != nil {
		t.Fatalf("DeleteCustomLesson: %v", err)
	}

	got, err := store.CustomLessons()
	if err != nil {
		t.Fatalf("CustomLessons: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("len = %d, want 0 after delete", len(got))
	}
}

func TestDeleteCustomLessonWithUnknownIDReturnsError(t *testing.T) {
	store := openTestStore(t)

	if err := store.DeleteCustomLesson("custom-nonexistent"); err == nil {
		t.Fatal("DeleteCustomLesson with an unknown id = nil error, want an error")
	}
}
