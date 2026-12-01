package store

import (
	"testing"

	"fiszki-server/internal/domain"
)

func TestResolvePromptSide(t *testing.T) {
	if got := resolvePromptSide(domain.StudyDirectionFrontToBack); got != "front" {
		t.Fatalf("expected front for front_to_back, got %q", got)
	}
	if got := resolvePromptSide(domain.StudyDirectionBackToFront); got != "back" {
		t.Fatalf("expected back for back_to_front, got %q", got)
	}
	if got := resolvePromptSide(""); got != "front" {
		t.Fatalf("expected front fallback for empty direction, got %q", got)
	}

	seenFront, seenBack := false, false
	for i := 0; i < 100; i++ {
		side := resolvePromptSide(domain.StudyDirectionMixed)
		if side != "front" && side != "back" {
			t.Fatalf("unexpected side %q for mixed", side)
		}
		if side == "front" {
			seenFront = true
		} else {
			seenBack = true
		}
	}
	if !seenFront || !seenBack {
		t.Fatalf("expected mixed direction to produce both front and back over 100 draws (front=%v, back=%v)", seenFront, seenBack)
	}
}
