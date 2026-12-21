package rating_test

import (
	"github.com/mashiike/rating"
	"math"
	"testing"
)

func referencePeriod() (rating.Rating, []rating.Rating, []float64) {
	return rating.New(1500, 200, .06), []rating.Rating{rating.New(1400, 30, .06), rating.New(1550, 100, .06), rating.New(1700, 300, .06)}, []float64{1, 0, 0}
}

func TestOfficialGlicko2Example(t *testing.T) {
	p, opponents, scores := referencePeriod()
	got, err := p.Update(opponents, scores, .5)
	if err != nil {
		t.Fatal(err)
	}
	r, rd, sigma := got.Values()
	// Glickman's worked example reports 1464.06, 151.52, 0.05999.
	if math.Abs(r-1464.06) > .02 || math.Abs(rd-151.52) > .02 || math.Abs(sigma-.05999598) > 1e-8 {
		t.Fatalf("got %.10f %.10f %.10f", r, rd, sigma)
	}
}

func TestPeriodReset(t *testing.T) {
	p, opponents, scores := referencePeriod()
	e := rating.NewEstimated(p)
	for i, o := range opponents {
		if err := e.ApplyMatch(o, scores[i]); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.Fix(.5); err != nil {
		t.Fatal(err)
	}
	expected, err := p.Update(opponents, scores, .5)
	if err != nil {
		t.Fatal(err)
	}
	if e.Fixed != expected || e.Accuracy != 0 || e.Improvement != 0 || e.Rating() != expected {
		t.Fatal("period not reset")
	}
	if err := e.Fix(.5); err != nil {
		t.Fatal(err)
	}
	want, err := expected.Update(nil, nil, .5)
	if err != nil {
		t.Fatal(err)
	}
	if e.Fixed != want {
		t.Fatal("matches reused")
	}
}

func TestInactivePeriod(t *testing.T) {
	p := rating.Default(.06)
	got, err := p.Update(nil, nil, .5)
	if err != nil {
		t.Fatal(err)
	}
	r, rd, sigma := got.Values()
	if r != 1500 || math.Abs(rd-math.Hypot(350, .06*173.7178)) > 1e-10 || sigma != .06 {
		t.Fatalf("got %v", got)
	}
}

func TestInvalidInputs(t *testing.T) {
	p := rating.Default(.06)
	for _, v := range []float64{math.NaN(), math.Inf(1), -1, 2} {
		if got, err := p.Update([]rating.Rating{p}, []float64{v}, .5); err == nil || got != p {
			t.Fatalf("accepted score %v", v)
		}
	}
	for _, v := range []float64{math.NaN(), math.Inf(1), 0, -1} {
		if got, err := p.Update(nil, nil, v); err == nil || got != p {
			t.Fatalf("accepted tau %v", v)
		}
	}
	if _, err := p.Update([]rating.Rating{rating.New(1500, -1, .06)}, []float64{1}, .5); err == nil {
		t.Fatal("negative RD accepted")
	}
	if _, err := rating.New(1500, 200, 0).Update(nil, nil, .5); err == nil {
		t.Fatal("zero volatility accepted")
	}
	e := rating.NewEstimated(p)
	if err := e.ApplyMatch(p, 1); err != nil {
		t.Fatal(err)
	}
	a, d := e.Accuracy, e.Improvement
	if err := e.Fix(math.NaN()); err == nil || e.Fixed != p || e.Accuracy != a || e.Improvement != d {
		t.Fatal("failed fix mutated state")
	}
}

func TestExtremeFavorite(t *testing.T) {
	p := rating.New(12000, 200, .06)
	o := rating.New(1500, 30, .06)
	got, err := p.Update([]rating.Rating{o}, []float64{1}, .5)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestVolatilityChanges(t *testing.T) {
	p := rating.New(1500, 50, .06)
	o := rating.New(2500, 50, .06)
	opponents := make([]rating.Rating, 30)
	scores := make([]float64, 30)
	for i := range opponents {
		opponents[i] = o
		scores[i] = 1
	}
	got, err := p.Update(opponents, scores, .5)
	if err != nil {
		t.Fatal(err)
	}
	_, _, sigma := got.Values()
	if sigma <= .06 {
		t.Fatalf("unexpected volatility %v", sigma)
	}
}

func TestSignedAndZeroDeviation(t *testing.T) {
	r := rating.New(-100, 0, .06)
	got, err := rating.Parse(rating.DefaultFormat, r.Format(rating.DefaultFormat))
	if err != nil || got != r {
		t.Fatalf("got %v (%v)", got, err)
	}
}

func FuzzUpdate(f *testing.F) {
	f.Add(1500.0, 200.0, 1400.0, 30.0, 1.0, .5)
	f.Add(10000.0, 50.0, 1500.0, 30.0, 0.0, .5)
	f.Fuzz(func(t *testing.T, r, rd, opp, ord, score, tau float64) {
		p := rating.New(r, rd, .06)
		got, err := p.Update([]rating.Rating{rating.New(opp, ord, .06)}, []float64{score}, tau)
		if err == nil {
			if err := got.Validate(); err != nil {
				t.Fatal(err)
			}
		} else if got != p && !math.IsNaN(r) && !math.IsNaN(rd) {
			t.Fatal("failed update changed rating")
		}
	})
}
