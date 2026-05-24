package database_test

import (
	"strings"
	"testing"

	"blogflow/internal/model/entity"
	"blogflow/pkg/database"
)

func TestContentModelsRegistersAllBlogContentTables(t *testing.T) {
	models := database.ContentModels()

	if len(models) != 4 {
		t.Fatalf("expected 4 content models, got %d", len(models))
	}

	expected := map[string]bool{
		"*entity.Category":      false,
		"*entity.Post":          false,
		"*entity.PostTag":       false,
		"*entity.PostParagraph": false,
	}

	for _, model := range models {
		switch model.(type) {
		case *entity.Category:
			expected["*entity.Category"] = true
		case *entity.Post:
			expected["*entity.Post"] = true
		case *entity.PostTag:
			expected["*entity.PostTag"] = true
		case *entity.PostParagraph:
			expected["*entity.PostParagraph"] = true
		}
	}

	for name, seen := range expected {
		if !seen {
			t.Fatalf("expected content model %s to be registered", name)
		}
	}
}

func TestAuthModelsRegistersUserTable(t *testing.T) {
	models := database.AuthModels()

	if len(models) != 1 {
		t.Fatalf("expected 1 auth model, got %d", len(models))
	}

	if _, ok := models[0].(*entity.User); !ok {
		t.Fatalf("expected user model, got %T", models[0])
	}
}

func TestAutoMigrateContentRejectsNilDB(t *testing.T) {
	err := database.AutoMigrateContent(nil)

	if err == nil {
		t.Fatal("expected nil db to return an error")
	}
	if !strings.Contains(err.Error(), "db is required") {
		t.Fatalf("expected db is required error, got %q", err.Error())
	}
}

func TestAutoMigrateAuthRejectsNilDB(t *testing.T) {
	err := database.AutoMigrateAuth(nil)

	if err == nil {
		t.Fatal("expected nil db to return an error")
	}
	if !strings.Contains(err.Error(), "db is required") {
		t.Fatalf("expected db is required error, got %q", err.Error())
	}
}
