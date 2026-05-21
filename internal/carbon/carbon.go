// Package carbon is a demo calculator that turns a free-form activity
// description into an estimated lifetime CO2e footprint and compares two of
// them. It is deliberately small and deterministic: a keyword/pattern parser
// (no NLP) feeds documented, illustrative emission factors.
//
// The comparison basis is a single human lifetime. Recurring activities
// (washing a cup N times a week, running a dishwasher) accumulate across the
// horizon; one-time purchases (buying N cups) are counted once. The lifetime
// total can be broken down into per-year/month/week averages via Report.Per.
package carbon

// Kind is the category of a parsed activity.
type Kind int

const (
	KindUnknown Kind = iota
	HandWash         // washing a cup/mug by hand
	Dishwasher       // running a dishwasher
	CupPurchase      // buying coffee cups/mugs
)

func (k Kind) String() string {
	switch k {
	case HandWash:
		return "hand wash"
	case Dishwasher:
		return "dishwasher"
	case CupPurchase:
		return "cup purchase"
	default:
		return "unknown"
	}
}

// Modifier is a qualifier extracted from the text that scales an activity's
// per-occurrence emissions (see modifierMultiplier).
type Modifier string

const (
	ModInefficient Modifier = "inefficient"
	ModEfficient   Modifier = "efficient"
	ModHot         Modifier = "hot"
	ModWarm        Modifier = "warm"
	ModCold        Modifier = "cold"
	ModOld         Modifier = "old"
	ModOlder       Modifier = "older"
	ModNew         Modifier = "new"
	ModNewer       Modifier = "newer"
)

// Activity is one parsed unit of behavior from a description string.
type Activity struct {
	Kind         Kind
	TimesPerWeek float64    // recurring frequency; 0 for one-time activities
	Count        int        // item count for purchases
	Modifiers    []Modifier // qualifiers affecting the emission factor
	Raw          string     // the source clause this came from
}

// Config controls the comparison horizon.
type Config struct {
	LifetimeYears float64 // <= 0 falls back to defaultLifetimeYears
}

func (c Config) years() float64 {
	if c.LifetimeYears <= 0 {
		return defaultLifetimeYears
	}
	return c.LifetimeYears
}

func (c Config) lifetimeWeeks() float64 { return c.years() * weeksPerYear }

// ActivityEstimate pairs a parsed activity with its lifetime emissions.
type ActivityEstimate struct {
	Activity   Activity
	LifetimeKg float64
}

// Report is the full estimate for one description string.
type Report struct {
	Description string
	Activities  []ActivityEstimate
	TotalKg     float64  // lifetime CO2e in kg
	Warnings    []string // clauses that could not be classified
	Config      Config
}

// Period is a sub-horizon used to break down a lifetime total.
type Period string

const (
	PerYear  Period = "year"
	PerMonth Period = "month"
	PerWeek  Period = "week"
)

// Per amortizes the lifetime total evenly across the given period. It answers
// "what does this footprint average out to per year/month/week?".
func (r Report) Per(p Period) float64 {
	years := r.Config.years()
	switch p {
	case PerYear:
		return r.TotalKg / years
	case PerMonth:
		return r.TotalKg / (years * 12)
	case PerWeek:
		return r.TotalKg / (years * weeksPerYear)
	default:
		return r.TotalKg
	}
}

// Comparison is the result of comparing two descriptions.
type Comparison struct {
	A, B       Report
	DeltaKg    float64 // B.TotalKg - A.TotalKg
	DeltaPct   float64 // delta relative to A, in percent
	LowerLabel string  // "A", "B", or "equal" — the lower-emission side
}

// Estimate parses one description and computes its lifetime footprint.
func Estimate(description string, cfg Config) Report {
	activities, warnings := parse(description)
	r := Report{Description: description, Warnings: warnings, Config: cfg}
	for _, a := range activities {
		kg := lifetimeEmissions(a, cfg)
		r.Activities = append(r.Activities, ActivityEstimate{Activity: a, LifetimeKg: kg})
		r.TotalKg += kg
	}
	return r
}

// Compare estimates two descriptions and reports the difference between them.
func Compare(a, b string, cfg Config) Comparison {
	ra := Estimate(a, cfg)
	rb := Estimate(b, cfg)
	c := Comparison{A: ra, B: rb, DeltaKg: rb.TotalKg - ra.TotalKg}
	if ra.TotalKg != 0 {
		c.DeltaPct = c.DeltaKg / ra.TotalKg * 100
	}
	switch {
	case ra.TotalKg < rb.TotalKg:
		c.LowerLabel = "A"
	case rb.TotalKg < ra.TotalKg:
		c.LowerLabel = "B"
	default:
		c.LowerLabel = "equal"
	}
	return c
}
