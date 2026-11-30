// Open-sourced by BaoLT

// Random encounter creature selection: rolls each slot against map_creature start/end rates, so the rare and elite rows
// (boss_flag 1/2, usually the last 0.5-1% of the range) can appear. At most one rare/elite creature per battle; gaps in
// the rate table and extra rare rolls fall back to a random normal creature. Maps whose rows are all boss rows never
// trigger random encounters. Enemy count is clamped to the map's basic_min_num/basic_max_num when those are set.
package combat

import (
	"math/rand"

	"mcgame-server/internal/gamedata/models"
)

func hasNormalMapCreature(entries []*models.MapCreatureTemplate) bool {
	for _, entry := range entries {
		if entry != nil && entry.BossFlag == 0 {
			return true
		}
	}
	return false
}

func clampEnemyCountToMap(count int, mapTemplate *models.MapTemplate) int {
	if mapTemplate == nil {
		return count
	}
	minNum := int(mapTemplate.BasicMinNum)
	maxNum := int(mapTemplate.BasicMaxNum)
	if maxNum > 0 && count > maxNum {
		count = maxNum
	}
	if minNum > 0 && count < minNum {
		count = minNum
	}
	return count
}

func (h *Handler) selectRandomMapCreatures(entries []*models.MapCreatureTemplate, count int) []*models.MapCreatureTemplate {
	return selectMapCreaturesWithRoll(entries, count, func() float64 { return rand.Float64() * 100 }, rand.Intn)
}

func selectMapCreaturesWithRoll(entries []*models.MapCreatureTemplate, count int, roll func() float64, pick func(int) int) []*models.MapCreatureTemplate {
	if len(entries) == 0 || count <= 0 {
		return nil
	}

	normal := make([]*models.MapCreatureTemplate, 0, len(entries))
	for _, entry := range entries {
		if entry != nil && entry.BossFlag == 0 {
			normal = append(normal, entry)
		}
	}
	if len(normal) == 0 {
		return nil
	}

	selected := make([]*models.MapCreatureTemplate, 0, count)
	rareTaken := false
	for i := 0; i < count; i++ {
		value := roll()
		var match *models.MapCreatureTemplate
		for _, entry := range entries {
			if entry != nil && value >= entry.StartRate && value < entry.EndRate {
				match = entry
				break
			}
		}
		if match != nil && match.BossFlag > 0 {
			if rareTaken {
				match = nil
			} else {
				rareTaken = true
			}
		}
		if match == nil {
			match = normal[pick(len(normal))]
		}
		selected = append(selected, match)
	}

	return selected
}
