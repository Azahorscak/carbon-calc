package carbon

// Emission factors and modifier multipliers for the demo calculator.
//
// Every value here is a rough, illustrative estimate in kg CO2e — chosen to
// make the comparison legible, not to be scientifically precise. They are
// centralized in this file so they are trivial to tune in one place.
const (
	// gridKgCO2ePerKWh is a typical mixed-grid electricity carbon intensity.
	gridKgCO2ePerKWh = 0.40

	// handWashBaseKgCO2e is one hand-wash of a single cup with an efficient
	// warm rinse: ~2 L of water heated a modest amount. Roughly 0.075 kWh of
	// heating times the grid factor above.
	handWashBaseKgCO2e = 0.075 * gridKgCO2ePerKWh // 0.03

	// dishwasherBaseKgCO2e is one cycle of a modern dishwasher (energy incl.
	// water heating), ~1.1 kWh times the grid factor.
	dishwasherBaseKgCO2e = 1.125 * gridKgCO2ePerKWh // 0.45

	// cupKgCO2e is the embodied (manufacturing) carbon of one ceramic mug.
	cupKgCO2e = 0.90

	// defaultLifetimeYears is the comparison horizon when none is configured,
	// approximately the global average human life expectancy.
	defaultLifetimeYears = 73.0

	// weeksPerYear converts the lifetime horizon into weeks for recurring
	// activities (365.25 days / 7).
	weeksPerYear = 365.25 / 7.0
)

// modifierMultiplier returns the combined factor that the given modifiers apply
// to a base per-occurrence emission, for the given activity kind. Modifiers
// that don't apply to a kind are ignored.
func modifierMultiplier(kind Kind, mods []Modifier) float64 {
	m := 1.0
	for _, mod := range mods {
		switch kind {
		case HandWash:
			switch mod {
			case ModInefficient:
				m *= 2.0 // more water, longer run
			case ModEfficient:
				m *= 0.7
			case ModHot:
				m *= 1.6 // hotter water = more heating energy
			case ModWarm:
				m *= 1.0 // the baseline assumption
			case ModCold:
				m *= 0.2 // little to no heating
			}
		case Dishwasher:
			switch mod {
			case ModOlder:
				m *= 1.2
			case ModOld:
				m *= 1.5
			case ModNewer:
				m *= 0.9
			case ModNew:
				m *= 0.8
			case ModEfficient:
				m *= 0.8
			case ModInefficient:
				m *= 1.3
			}
		}
	}
	return m
}
