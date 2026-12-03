package mongo

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/kitdoo/tomlights/internal/entities"
)

func TestListFilterSearchesFoldedWords(t *testing.T) {
	q := "Koliko KOŠTA, šina?"
	f := listFilter(&entities.FaqsList{SearchQuery: &q})
	words, ok := f["$and"].(bson.A)
	if !ok || len(words) != 3 {
		t.Fatalf("filter = %v", f)
	}
	if got := words[1].(bson.M)[FieldQuestionSearch].(bson.Regex).Pattern; got != "kosta" {
		t.Errorf("second word = %q", got)
	}
	if _, has := f[FieldDeletedAt]; !has {
		t.Error("deleted rows not excluded")
	}
	empty := " ?! "
	if _, has := listFilter(&entities.FaqsList{SearchQuery: &empty})["$and"]; has {
		t.Error("a query without words must not filter")
	}
}

func TestToModelFoldsQuestion(t *testing.T) {
	m := toModel(&entities.Faq{Question: "Da li je šina 48 V bezbedna?"})
	if m.QuestionSearch != "da li je sina 48 v bezbedna" {
		t.Errorf("question_search = %q", m.QuestionSearch)
	}
}
