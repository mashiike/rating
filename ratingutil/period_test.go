package ratingutil

import (
	"github.com/mashiike/rating"
	"testing"
	"time"
)

func TestMatchUsesPeriodStartRatings(t *testing.T) {
	cfg := NewConfig().WithRatingPeriod(time.Hour)
	svc := New(cfg)
	start := time.Unix(0, 0)
	ra, rb := rating.New(1500, 200, .06), rating.New(1700, 100, .06)
	a, b := svc.NewPlayer("a", ra, start), svc.NewPlayer("b", rb, start)
	m, err := svc.NewMatch(a, b)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := m.Add(a, 1); err != nil {
			t.Fatal(err)
		}
		if err := svc.ApplyWithTime(m, start.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Prepare(start.Add(time.Hour), cfg); err != nil {
		t.Fatal(err)
	}
	if err := b.Prepare(start.Add(time.Hour), cfg); err != nil {
		t.Fatal(err)
	}
	expected, err := ra.Update([]rating.Rating{rb, rb}, []float64{1, 1}, cfg.Tau)
	if err != nil {
		t.Fatal(err)
	}
	if a.Rating() != expected {
		t.Fatalf("got %v want %v", a.Rating(), expected)
	}
	expectedB, err := rb.Update([]rating.Rating{ra, ra}, []float64{0, 0}, cfg.Tau)
	if err != nil {
		t.Fatal(err)
	}
	if b.Rating() != expectedB {
		t.Fatalf("got %v want %v", b.Rating(), expectedB)
	}
	if err := a.Prepare(start.Add(2*time.Hour), cfg); err != nil {
		t.Fatal(err)
	}
	inactive, err := expected.Update(nil, nil, cfg.Tau)
	if err != nil {
		t.Fatal(err)
	}
	if a.Rating() != inactive {
		t.Fatal("reused old match results")
	}
}

func TestInvalidPeriod(t *testing.T) {
	cfg := NewConfig().WithRatingPeriod(0)
	p := New(cfg).NewPlayer("p", rating.Default(.06), time.Unix(0, 0))
	if err := p.Prepare(time.Unix(1, 0), cfg); err == nil {
		t.Fatal("accepted zero period")
	}
}
