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

func TestDefaultStudyGuidesIntegrity(t *testing.T) {
	guides := DefaultStudyGuides()
	if len(guides) < 12 {
		t.Fatalf("expected at least 12 study guides, got %d", len(guides))
	}
	seen := make(map[string]bool)
	stackCounts := make(map[string]int)
	for _, g := range guides {
		if g.Slug == "" || g.Title == "" || g.Stack == "" || g.Summary == "" {
			t.Fatalf("study guide missing required metadata: %+v", g)
		}
		if seen[g.Slug] {
			t.Fatalf("duplicate study guide slug: %s", g.Slug)
		}
		seen[g.Slug] = true
		stackCounts[g.Stack]++
		if len(g.Sections) == 0 {
			t.Fatalf("study guide %s has no sections", g.Slug)
		}
		if len(g.Cheatsheet) == 0 {
			t.Fatalf("study guide %s has no cheatsheet items", g.Slug)
		}
	}
	if stackCounts["go"] < 4 {
		t.Fatalf("expected at least 4 Go study guides, got %d", stackCounts["go"])
	}
	if stackCounts["sql"] < 4 {
		t.Fatalf("expected at least 4 MySQL/SQL study guides, got %d", stackCounts["sql"])
	}
}

