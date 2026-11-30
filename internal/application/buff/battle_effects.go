// Open-sourced by BaoLT

// Battle-facing reads of active buffs. ActiveBuffIDs feeds the encounter rules (no encounters, constant encounters,
// encounters while standing still, full enemy groups). ExpMultipliers turns TBL_BUFF props 24 (character exp) and
// 25 (pet exp) into battle exp multipliers: a value of 100 or more is a straight multiplier in percent (150 = x1.5,
// 300 = x3) and the largest one wins; a smaller value is an additive bonus in percent (3 = +3%) and these add up.
package buff

import (
	"context"

	"mcgame-server/internal/gamedata/models"
)

const (
	buffPropCharacterExp = 24
	buffPropPetExp       = 25
)

func (s *Service) ActiveBuffIDs(ctx context.Context, characterID int64) map[int]bool {
	result := make(map[int]bool)
	active, err := s.ListActive(ctx, characterID)
	if err != nil {
		return result
	}
	for _, b := range active {
		result[b.BuffID] = true
	}
	return result
}

func (s *Service) ExpMultipliers(ctx context.Context, characterID int64) (float64, float64) {
	if s == nil || s.gameData == nil {
		return 1, 1
	}
	active, err := s.ListActive(ctx, characterID)
	if err != nil {
		return 1, 1
	}
	templates := make([]*models.BuffTemplate, 0, len(active))
	for _, b := range active {
		if tpl := s.gameData.GetBuff(b.BuffID); tpl != nil {
			templates = append(templates, tpl)
		}
	}
	return expMultiplierFromTemplates(templates, buffPropCharacterExp), expMultiplierFromTemplates(templates, buffPropPetExp)
}

func expMultiplierFromTemplates(templates []*models.BuffTemplate, propID int) float64 {
	best := 1.0
	bonus := 0.0
	for _, tpl := range templates {
		props := []float64{tpl.Prop1, tpl.Prop2, tpl.Prop3, tpl.Prop4, tpl.Prop5, tpl.Prop6}
		values := []float64{tpl.PropNum1, tpl.PropNum2, tpl.PropNum3, tpl.PropNum4, tpl.PropNum5, tpl.PropNum6}
		for i, prop := range props {
			if int(prop) != propID || values[i] <= 0 {
				continue
			}
			if values[i] >= 100 {
				if m := values[i] / 100; m > best {
					best = m
				}
				continue
			}
			bonus += values[i] / 100
		}
	}
	return best * (1 + bonus)
}
