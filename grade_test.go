package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadGrades(t *testing.T) {
	input := `student,assignment,score
ada,quiz,80
ada,exam,90
`
	rows, err := ReadGrades(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if rows[0].Student != "ada" || rows[1].Assignment != "exam" {
		t.Fatalf("unexpected rows: %#v", rows)
	}
}

func TestWeightedAverages(t *testing.T) {
	rows := []GradeRow{
		{Student: "ada", Assignment: "quiz", Score: 80},
		{Student: "ada", Assignment: "exam", Score: 90},
		{Student: "lin", Assignment: "quiz", Score: 100},
	}
	weights := map[string]float64{"quiz": 1, "exam": 3}
	results, err := WeightedAverages(rows, weights)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if results[0].Student != "ada" || results[0].Average != 87.5 {
		t.Fatalf("ada result: %#v", results[0])
	}
	if results[0].Credits != 4 {
		t.Fatalf("ada credits: %v", results[0].Credits)
	}
}

func TestParseWeightsRejectsZero(t *testing.T) {
	if _, err := ParseWeights([]byte(`{"quiz":0}`)); err == nil {
		t.Fatal("expected an error for a zero weight")
	}
}

func TestParseWeightsRejectsNegative(t *testing.T) {
	if _, err := ParseWeights([]byte(`{"quiz":-2}`)); err == nil {
		t.Fatal("expected an error for a negative weight")
	}
}

func TestLoadWeightsFromHTTP(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"quiz":2,"exam":5}`))
	}))
	defer server.Close()

	weights, err := LoadWeights(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if weights["exam"] != 5 {
		t.Fatalf("exam weight: %v", weights["exam"])
	}
}
