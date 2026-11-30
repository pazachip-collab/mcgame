// Open-sourced by BaoLT

package buff

import (
	"math"
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func TestExpMultiplierFromTemplates(t *testing.T) {
	x3 := &models.BuffTemplate{Prop1: 24, Prop2: 25, PropNum1: 300, PropNum2: 300}
	x15 := &models.BuffTemplate{Prop1: 24, Prop2: 25, PropNum1: 150, PropNum2: 150}
	petX3 := &models.BuffTemplate{Prop1: 25, PropNum1: 300}
	title := &models.BuffTemplate{Prop1: 24, Prop2: 25, PropNum1: 3, PropNum2: 3}

	cases := []struct {
		name      string
		templates []*models.BuffTemplate
		prop      int
		want      float64
	}{
		{"none", nil, buffPropCharacterExp, 1},
		{"largest book wins", []*models.BuffTemplate{x15, x3}, buffPropCharacterExp, 3},
		{"pet only book", []*models.BuffTemplate{petX3}, buffPropCharacterExp, 1},
		{"pet only book for pet", []*models.BuffTemplate{petX3}, buffPropPetExp, 3},
		{"title bonus on top", []*models.BuffTemplate{x3, title}, buffPropCharacterExp, 3.09},
	}
	for _, tc := range cases {
		if got := expMultiplierFromTemplates(tc.templates, tc.prop); math.Abs(got-tc.want) > 1e-9 {
			t.Fatalf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
