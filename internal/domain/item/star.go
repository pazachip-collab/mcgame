// Open-sourced by BaoLT

// Equipment star multipliers scale main-property values by star level; shared by character and pet equipment stat aggregation.
package item

var equipStarMultipliers = [11]float64{1, 1.1, 1.21, 1.33, 1.46, 1.61, 1.77, 1.94, 2.14, 2.36, 2.6}

func EquipStarMultiplier(starLevel int) float64 {
	if starLevel <= 0 {
		return 1
	}
	if starLevel >= len(equipStarMultipliers) {
		return equipStarMultipliers[len(equipStarMultipliers)-1]
	}
	return equipStarMultipliers[starLevel]
}

func ScaleByStar(value, starLevel int) int {
	return int(float64(value) * EquipStarMultiplier(starLevel))
}
