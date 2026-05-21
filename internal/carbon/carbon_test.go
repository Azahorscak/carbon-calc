package carbon

import (
	"math"
	"testing"
)

const (
	exampleA = "inefficiently washing a coffee cup with warm hot water 4 times a week, and purchasing 4 coffee cups"
	exampleB = "running a slightly older dishwasher once a week, and purchasing 12 coffee cups"
)

func approx(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %.4f, want %.4f (±%.4f)", name, got, want, tol)
	}
}

func hasMod(mods []Modifier, m Modifier) bool {
	for _, x := range mods {
		if x == m {
			return true
		}
	}
	return false
}

func TestEstimateExampleA(t *testing.T) {
	r := Estimate(exampleA, Config{})
	if len(r.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", r.Warnings)
	}
	if len(r.Activities) != 2 {
		t.Fatalf("got %d activities, want 2", len(r.Activities))
	}

	wash := r.Activities[0].Activity
	if wash.Kind != HandWash {
		t.Errorf("activity 0 kind = %v, want HandWash", wash.Kind)
	}
	approx(t, "washes/week", wash.TimesPerWeek, 4, 1e-9)
	for _, m := range []Modifier{ModInefficient, ModWarm, ModHot} {
		if !hasMod(wash.Modifiers, m) {
			t.Errorf("hand wash missing modifier %q (got %v)", m, wash.Modifiers)
		}
	}

	cups := r.Activities[1].Activity
	if cups.Kind != CupPurchase {
		t.Errorf("activity 1 kind = %v, want CupPurchase", cups.Kind)
	}
	if cups.Count != 4 {
		t.Errorf("cup count = %d, want 4", cups.Count)
	}

	// 0.03 * (2.0*1.6) * 4 washes/wk * 73yr*weeksPerYear + 4 cups * 0.90
	approx(t, "total A", r.TotalKg, 1466.270, 0.5)
}

func TestEstimateExampleB(t *testing.T) {
	r := Estimate(exampleB, Config{})
	if len(r.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", r.Warnings)
	}
	if len(r.Activities) != 2 {
		t.Fatalf("got %d activities, want 2", len(r.Activities))
	}

	dw := r.Activities[0].Activity
	if dw.Kind != Dishwasher {
		t.Errorf("activity 0 kind = %v, want Dishwasher", dw.Kind)
	}
	approx(t, "cycles/week", dw.TimesPerWeek, 1, 1e-9)
	if !hasMod(dw.Modifiers, ModOlder) {
		t.Errorf("dishwasher missing ModOlder (got %v)", dw.Modifiers)
	}
	if hasMod(dw.Modifiers, ModOld) {
		t.Errorf("dishwasher should not carry ModOld for 'older' (got %v)", dw.Modifiers)
	}

	if c := r.Activities[1].Activity.Count; c != 12 {
		t.Errorf("cup count = %d, want 12", c)
	}

	// 0.45 * 1.2 * 1 cycle/wk * 73yr*weeksPerYear + 12 cups * 0.90
	approx(t, "total B", r.TotalKg, 2067.679, 0.5)
}

func TestCompareExamples(t *testing.T) {
	c := Compare(exampleA, exampleB, Config{})
	if c.LowerLabel != "A" {
		t.Errorf("LowerLabel = %q, want A (hand-washing should emit less here)", c.LowerLabel)
	}
	approx(t, "deltaKg", c.DeltaKg, c.B.TotalKg-c.A.TotalKg, 1e-9)
	approx(t, "deltaPct", c.DeltaPct, 41.0, 1.0)
	if c.DeltaKg <= 0 {
		t.Errorf("expected B to exceed A, deltaKg = %.3f", c.DeltaKg)
	}
}

func TestPerBreakdown(t *testing.T) {
	r := Estimate(exampleA, Config{}) // default 73-year lifetime
	approx(t, "per year", r.Per(PerYear), r.TotalKg/73, 1e-9)
	approx(t, "per month", r.Per(PerMonth), r.TotalKg/(73*12), 1e-9)
	approx(t, "per week", r.Per(PerWeek), r.TotalKg/(73*weeksPerYear), 1e-9)

	// Sanity: a year is ~12 months and ~52 weeks of the per-period averages.
	approx(t, "year ≈ 12*month", r.Per(PerYear), 12*r.Per(PerMonth), 1e-6)
}

func TestConfigurableLifetimeScalesRecurring(t *testing.T) {
	short := Estimate(exampleB, Config{LifetimeYears: 1})
	long := Estimate(exampleB, Config{LifetimeYears: 2})
	// Recurring dishwasher emissions double; the one-time 12 cups (10.8 kg) do not.
	recurringShort := short.TotalKg - 10.8
	recurringLong := long.TotalKg - 10.8
	approx(t, "recurring doubles", recurringLong, 2*recurringShort, 1e-6)
}

func TestParseEdgeCases(t *testing.T) {
	t.Run("unclassified clause becomes a warning", func(t *testing.T) {
		r := Estimate("riding a bike to work every day", Config{})
		if len(r.Activities) != 0 {
			t.Errorf("expected no activities, got %d", len(r.Activities))
		}
		if len(r.Warnings) != 1 {
			t.Errorf("expected 1 warning, got %v", r.Warnings)
		}
		if r.TotalKg != 0 {
			t.Errorf("total = %.3f, want 0", r.TotalKg)
		}
	})

	t.Run("purchase without a number defaults to 1", func(t *testing.T) {
		r := Estimate("purchasing coffee mugs", Config{})
		if len(r.Activities) != 1 || r.Activities[0].Activity.Count != 1 {
			t.Fatalf("expected 1 mug, got %+v", r.Activities)
		}
		approx(t, "one mug", r.TotalKg, 0.90, 1e-9)
	})

	t.Run("number words and per-day frequency", func(t *testing.T) {
		r := Estimate("washing a mug twice a day", Config{})
		if len(r.Activities) != 1 {
			t.Fatalf("got %d activities, want 1", len(r.Activities))
		}
		approx(t, "twice a day", r.Activities[0].Activity.TimesPerWeek, 14, 1e-9)
	})

	t.Run("empty input", func(t *testing.T) {
		r := Estimate("   ", Config{})
		if len(r.Activities) != 0 || len(r.Warnings) != 0 || r.TotalKg != 0 {
			t.Errorf("expected empty report, got %+v", r)
		}
	})

	t.Run("mixed known and unknown clauses", func(t *testing.T) {
		r := Estimate("running a dishwasher once a week, and jogging", Config{})
		if len(r.Activities) != 1 {
			t.Errorf("expected 1 activity, got %d", len(r.Activities))
		}
		if len(r.Warnings) != 1 {
			t.Errorf("expected 1 warning, got %v", r.Warnings)
		}
	})
}
