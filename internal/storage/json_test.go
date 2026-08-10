package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"tui-todo-listapp/internal/todo"
)

func TestJSONStoreLoadSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todos.json")
	s := NewJSONStore(path)
	got, err := s.Load(context.Background())
	if err != nil || got != nil {
		t.Fatalf("missing load: %#v %v", got, err)
	}
	want := []todo.Todo{{ID: "1", Text: "x"}}
	if err := s.Save(context.Background(), want); err != nil {
		t.Fatal(err)
	}
	got, err = s.Load(context.Background())
	if err != nil || len(got) != 1 || got[0].Text != "x" {
		t.Fatalf("load: %#v %v", got, err)
	}
}

func TestJSONStoreMalformed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todos.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewJSONStore(path).Load(context.Background()); err == nil {
		t.Fatal("expected malformed error")
	}
}
