package carbon

import (
	"regexp"
	"strconv"
	"strings"
)

// parse splits a description into clauses and classifies each one. Clauses that
// don't match a known activity are returned as warnings rather than failing the
// whole parse, so a comparison can still run on the parts that were understood.
func parse(description string) (activities []Activity, warnings []string) {
	for _, clause := range splitClauses(description) {
		if a, ok := parseClause(clause); ok {
			activities = append(activities, a)
		} else {
			warnings = append(warnings, "could not classify: "+strings.TrimSpace(clause))
		}
	}
	return activities, warnings
}

// clauseSplit breaks on commas and the word "and" (with word boundaries, so
// "hand" is not split).
var clauseSplit = regexp.MustCompile(`(?i)\s*(?:,|\band\b)\s*`)

func splitClauses(s string) []string {
	var out []string
	for _, p := range clauseSplit.Split(s, -1) {
		if strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseClause(clause string) (Activity, bool) {
	words := tokenize(clause)
	a := Activity{Raw: strings.TrimSpace(clause), Modifiers: detectModifiers(words)}

	hasCup := containsAny(words, "cup", "cups", "mug", "mugs")
	switch {
	case contains(words, "dishwasher"):
		a.Kind = Dishwasher
		a.TimesPerWeek = frequencyPerWeek(words)
	case containsAny(words, "wash", "washing", "washes", "washed") && hasCup:
		a.Kind = HandWash
		a.TimesPerWeek = frequencyPerWeek(words)
	case containsAny(words, "purchasing", "purchase", "purchased", "buy", "buying", "bought") && hasCup:
		a.Kind = CupPurchase
		a.Count = intNumber(words, 1)
	default:
		return Activity{}, false
	}
	return a, true
}

var tokenRe = regexp.MustCompile(`[a-z0-9]+`)

func tokenize(s string) []string {
	return tokenRe.FindAllString(strings.ToLower(s), -1)
}

func detectModifiers(words []string) []Modifier {
	var mods []Modifier
	add := func(present bool, m Modifier) {
		if present {
			mods = append(mods, m)
		}
	}
	add(contains(words, "inefficiently") || contains(words, "inefficient"), ModInefficient)
	add(contains(words, "efficiently") || contains(words, "efficient"), ModEfficient)
	add(contains(words, "hot"), ModHot)
	add(contains(words, "warm"), ModWarm)
	add(contains(words, "cold"), ModCold)
	add(contains(words, "older"), ModOlder)
	add(contains(words, "old"), ModOld)
	add(contains(words, "newer"), ModNewer)
	add(contains(words, "new"), ModNew)
	return mods
}

// frequencyPerWeek interprets phrases like "4 times a week", "once a day", or
// "twice a month" as a per-week rate. An unknown period defaults to weekly.
func frequencyPerWeek(words []string) float64 {
	n := floatNumber(words, 1)
	switch {
	case containsAny(words, "day", "daily"):
		return n * 7
	case containsAny(words, "month", "monthly"):
		return n * 12 / weeksPerYear
	case containsAny(words, "year", "yearly", "annually"):
		return n / weeksPerYear
	default: // week / weekly / unspecified
		return n
	}
}

var numberWords = map[string]float64{
	"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
	"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10, "eleven": 11,
	"twelve": 12, "once": 1, "twice": 2, "thrice": 3,
}

// floatNumber returns the first digit or number-word found, else def.
func floatNumber(words []string, def float64) float64 {
	for _, w := range words {
		if v, err := strconv.Atoi(w); err == nil {
			return float64(v)
		}
		if v, ok := numberWords[w]; ok {
			return v
		}
	}
	return def
}

func intNumber(words []string, def int) int {
	for _, w := range words {
		if v, err := strconv.Atoi(w); err == nil {
			return v
		}
		if v, ok := numberWords[w]; ok {
			return int(v)
		}
	}
	return def
}

func contains(words []string, target string) bool {
	for _, w := range words {
		if w == target {
			return true
		}
	}
	return false
}

func containsAny(words []string, targets ...string) bool {
	for _, t := range targets {
		if contains(words, t) {
			return true
		}
	}
	return false
}
