package resolve

import (
	"testing"

	"semver-resolver/internal/semver"
)

func mustV(t *testing.T, s string) semver.Version {
	t.Helper()
	v, err := semver.Parse(s)
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return v
}

func TestHighest_PicksHighest(t *testing.T) {
	c, _ := semver.ParseConstraint("^1.2.3")
	cands := []semver.Version{mustV(t, "1.2.0"), mustV(t, "1.2.3"), mustV(t, "1.9.0"), mustV(t, "2.0.0")}
	best, found := Highest(c, cands)
	if !found || best.String() != "1.9.0" {
		t.Fatalf("expected 1.9.0, got %s (found=%v)", best, found)
	}
}

func TestHighest_None(t *testing.T) {
	c, _ := semver.ParseConstraint(">=3.0.0")
	cands := []semver.Version{mustV(t, "1.0.0"), mustV(t, "2.0.0")}
	if _, found := Highest(c, cands); found {
		t.Fatalf("expected no match")
	}
}

func TestHighest_EmptyCandidates(t *testing.T) {
	c, _ := semver.ParseConstraint("*")
	if _, found := Highest(c, nil); found {
		t.Fatalf("expected no match for empty candidates")
	}
}

func TestParseCandidates(t *testing.T) {
	cands, err := ParseCandidates(" 1.0.0 , 2.0.0 ,, 3.0.0 ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cands) != 3 {
		t.Fatalf("expected 3 candidates, got %d", len(cands))
	}
}

func TestParseCandidates_Invalid(t *testing.T) {
	if _, err := ParseCandidates("1.0.0,bad"); err == nil {
		t.Fatalf("expected error for invalid candidate")
	}
}

func TestParseCandidates_ResultsIndependent(t *testing.T) {
	a, err := ParseCandidates("1.0.0,1.1.0")
	if err != nil {
		t.Fatalf("first parse: %v", err)
	}
	if len(a) != 2 || a[0].String() != "1.0.0" || a[1].String() != "1.1.0" {
		t.Fatalf("first result: %v", a)
	}
	b, err := ParseCandidates("2.0.0")
	if err != nil {
		t.Fatalf("second parse: %v", err)
	}
	if len(b) != 1 || b[0].String() != "2.0.0" {
		t.Fatalf("second result: %v", b)
	}
	if len(a) != 2 || a[0].String() != "1.0.0" || a[1].String() != "1.1.0" {
		t.Fatalf("first result mutated after second parse: %v", a)
	}
}
