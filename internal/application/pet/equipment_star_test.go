package pet

import (
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

func TestAddPetEquipmentItemBonusesScalesMainPropsByStar(t *testing.T) {
	template := &models.EquiptTemplateTemplate{MainProp1: 1, MainPropNum1: 100, MainProp2: 3, MainPropNum2: 50, Prop1: 4, PropNum1: 10}
	cases := []struct {
		star      int
		wantMain1 int
		wantMain2 int
		wantProp1 int
	}{
		{0, 100, 50, 10},
		{1, 110, 55, 10},
		{5, 161, 80, 10},
		{10, 260, 130, 10},
		{15, 260, 130, 10},
	}
	for _, tc := range cases {
		bonuses := domainpet.NewEquipmentStatBonuses()
		item := &domainitem.Item{TemplateID: 1, StarLevel: tc.star}
		addPetEquipmentItemBonuses(&bonuses, item, template)
		if got := bonuses.Flat[1]; got != tc.wantMain1 {
			t.Errorf("star %d main1 = %d, want %d", tc.star, got, tc.wantMain1)
		}
		if got := bonuses.Flat[3]; got != tc.wantMain2 {
			t.Errorf("star %d main2 = %d, want %d", tc.star, got, tc.wantMain2)
		}
		if got := bonuses.Flat[4]; got != tc.wantProp1 {
			t.Errorf("star %d prop1 = %d, want %d", tc.star, got, tc.wantProp1)
		}
	}
}
