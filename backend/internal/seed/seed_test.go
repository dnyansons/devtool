package seed

import (
	"testing"

	"Dnyansons/internal/models"
)

func TestAllQuestionsIntegrityAndCounts(t *testing.T) {
	all := AllQuestions()
	seenSlugs := make(map[string]bool)
	counts := make(map[string]int)

	for _, q := range all {
		if q.Slug == "" || q.Title == "" || q.Category == "" {
			t.Fatalf("question missing required fields: %+v", q)
		}
		if seenSlugs[q.Slug] {
			t.Fatalf("duplicate slug detected: %s", q.Slug)
		}
		seenSlugs[q.Slug] = true
		counts[q.Category]++

		if q.Category == models.CategoryOutputPrediction {
			if len(q.Options) < 2 || q.CorrectOption == "" {
				t.Fatalf("output prediction %s missing options or correct_option", q.Slug)
			}
		}
		if q.Category == models.CategoryCodingChallenge || q.Category == models.CategoryPracticalExercise {
			if q.StarterCode == "" || q.SolutionCode == "" || q.ExpectedOutput == "" {
				t.Fatalf("runnable question %s missing starter/solution/expected_output", q.Slug)
			}
		}
	}

	expectedCats := []string{
		models.CategoryGo,
		models.CategoryPHP,
		models.CategorySQL,
		models.CategoryReact,
		models.CategoryNodeJS,
		models.CategoryCodingChallenge,
		models.CategoryOutputPrediction,
		models.CategoryPracticalExercise,
	}

	for _, cat := range expectedCats {
		t.Logf("category=%s count=%d", cat, counts[cat])
		if counts[cat] < 25 {
			t.Errorf("category %s has %d questions, expected at least 25", cat, counts[cat])
		}
	}
	t.Logf("total=%d", len(all))
}
