package domain

import "testing"

func TestRating_IsValid(t *testing.T) {
	valid := []Rating{RatingAgain, RatingHard, RatingGood, RatingEasy}
	for _, r := range valid {
		if !r.IsValid() {
			t.Fatalf("expected rating %d to be valid", r)
		}
	}

	invalid := []Rating{-1, 0, 5, 100}
	for _, r := range invalid {
		if r.IsValid() {
			t.Fatalf("expected rating %d to be invalid", r)
		}
	}
}

func TestStudyDirection_IsValid(t *testing.T) {
	valid := []StudyDirection{
		StudyDirectionFrontToBack,
		StudyDirectionBackToFront,
		StudyDirectionMixed,
	}
	for _, d := range valid {
		if !d.IsValid() {
			t.Fatalf("expected study direction %q to be valid", d)
		}
	}

	invalid := []StudyDirection{"", "random", "FRONT_TO_BACK", "both"}
	for _, d := range invalid {
		if d.IsValid() {
			t.Fatalf("expected study direction %q to be invalid", d)
		}
	}
}
