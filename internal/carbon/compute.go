package carbon

// lifetimeEmissions returns the kg CO2e an activity contributes over the
// configured lifetime. Recurring activities accumulate across the horizon;
// purchases are counted once.
func lifetimeEmissions(a Activity, cfg Config) float64 {
	weeks := cfg.lifetimeWeeks()
	switch a.Kind {
	case HandWash:
		return handWashBaseKgCO2e * modifierMultiplier(HandWash, a.Modifiers) * a.TimesPerWeek * weeks
	case Dishwasher:
		return dishwasherBaseKgCO2e * modifierMultiplier(Dishwasher, a.Modifiers) * a.TimesPerWeek * weeks
	case CupPurchase:
		return float64(a.Count) * cupKgCO2e
	default:
		return 0
	}
}
