// Open-sourced by BaoLT

// Tests for game_tuning reward multipliers applied to battle rewards.
package combat

import (
	"testing"

	domcombat "mcgame-server/internal/domain/combat"
)

type fakeRewardRates struct {
	exp, drop, gold float64
}

func (f fakeRewardRates) ExpMultiplier() float64  { return f.exp }
func (f fakeRewardRates) DropMultiplier() float64 { return f.drop }
func (f fakeRewardRates) GoldMultiplier() float64 { return f.gold }

func TestApplyRewardRates_ScalesExpAndMoney(t *testing.T) {
	s := &Service{}
	s.SetRewardRates(fakeRewardRates{exp: 2.5, drop: 1, gold: 3})
	result := &domcombat.BattleResult{ExpReward: 100, MoneyReward: 40}

	s.applyRewardRates(&domcombat.Battle{}, result)

	if result.ExpReward != 250 {
		t.Fatalf("ExpReward = %d, want 250", result.ExpReward)
	}
	if result.MoneyReward != 120 {
		t.Fatalf("MoneyReward = %d, want 120", result.MoneyReward)
	}
}

func TestApplyRewardRates_NoRatesOrInvalidKeepsValues(t *testing.T) {
	for _, s := range []*Service{{}, {rewardRates: fakeRewardRates{exp: 0, drop: -1, gold: 0}}} {
		result := &domcombat.BattleResult{ExpReward: 100, MoneyReward: 40}
		s.applyRewardRates(nil, result)
		if result.ExpReward != 100 || result.MoneyReward != 40 {
			t.Fatalf("rewards = %d/%d, want 100/40", result.ExpReward, result.MoneyReward)
		}
		if got := s.scaledLootRate(500); got != 500 {
			t.Fatalf("scaledLootRate(500) = %d, want 500", got)
		}
	}
}

func TestScaleLootRate_CapsAtMax(t *testing.T) {
	cases := []struct {
		rate int
		mult float64
		want int
	}{
		{rate: 500, mult: 2, want: 1000},
		{rate: 40000, mult: 2, want: maxLootRate},
		{rate: 1, mult: 0.1, want: 1},
		{rate: 0, mult: 5, want: 0},
	}
	for _, c := range cases {
		if got := scaleLootRate(c.rate, c.mult); got != c.want {
			t.Fatalf("scaleLootRate(%d, %v) = %d, want %d", c.rate, c.mult, got, c.want)
		}
	}
}
