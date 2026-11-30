// Open-sourced by BaoLT

// Reward rate multipliers applied to battle rewards.
// RewardRates is satisfied by the config store (game_tuning: exp_multiplier,
// drop_multiplier, gold_multiplier), so dashboard changes apply without a restart.
// Experience is also scaled by the battle map's exp_multi (data_tbl_map).
// Non-positive multipliers fall back to 1.0. Drop rates stay on the 1..50000 scale.
// Per-character exp buffs (EXP books, titles) come from ExpBuffProvider and scale each character's and pet's share.
package combat

import (
	"context"
	"math"

	domcombat "mcgame-server/internal/domain/combat"
)

const maxLootRate = 50000

type RewardRates interface {
	ExpMultiplier() float64
	DropMultiplier() float64
	GoldMultiplier() float64
}

func (s *Service) SetRewardRates(rates RewardRates) {
	s.rewardRates = rates
}

type ExpBuffProvider interface {
	ExpMultipliers(ctx context.Context, characterID int64) (float64, float64)
}

func (s *Service) SetExpBuffProvider(provider ExpBuffProvider) {
	s.expBuffs = provider
}

func (s *Service) expBuffMultipliers(ctx context.Context, characterID int64) (float64, float64) {
	if s.expBuffs == nil {
		return 1, 1
	}
	charMul, petMul := s.expBuffs.ExpMultipliers(ctx, characterID)
	return positiveMultiplier(charMul), positiveMultiplier(petMul)
}

func (s *Service) expRateMultiplier() float64 {
	if s.rewardRates == nil {
		return 1.0
	}
	return positiveMultiplier(s.rewardRates.ExpMultiplier())
}

func (s *Service) dropRateMultiplier() float64 {
	if s.rewardRates == nil {
		return 1.0
	}
	return positiveMultiplier(s.rewardRates.DropMultiplier())
}

func (s *Service) goldRateMultiplier() float64 {
	if s.rewardRates == nil {
		return 1.0
	}
	return positiveMultiplier(s.rewardRates.GoldMultiplier())
}

func (s *Service) mapExpMultiplier(battle *domcombat.Battle) float64 {
	if battle == nil || battle.MapID <= 0 {
		return 1.0
	}
	gm := s.getGameDataManager()
	if gm == nil {
		return 1.0
	}
	mt := gm.GetMap(battle.MapID)
	if mt == nil {
		return 1.0
	}
	return positiveMultiplier(mt.ExpMulti)
}

func (s *Service) applyRewardRates(battle *domcombat.Battle, result *domcombat.BattleResult) {
	if result == nil {
		return
	}
	result.ExpReward = scaleReward(result.ExpReward, s.expRateMultiplier()*s.mapExpMultiplier(battle))
	result.MoneyReward = scaleReward(result.MoneyReward, s.goldRateMultiplier())
}

func (s *Service) scaledLootRate(rate int) int {
	return scaleLootRate(rate, s.dropRateMultiplier())
}

func positiveMultiplier(m float64) float64 {
	if m <= 0 || math.IsNaN(m) || math.IsInf(m, 0) {
		return 1.0
	}
	return m
}

func scaleReward(value int64, multiplier float64) int64 {
	if value <= 0 || multiplier == 1.0 {
		return value
	}
	return int64(math.Round(float64(value) * multiplier))
}

func scaleLootRate(rate int, multiplier float64) int {
	if rate <= 0 || multiplier == 1.0 {
		return rate
	}
	scaled := int(math.Round(float64(rate) * multiplier))
	if scaled < 1 {
		scaled = 1
	}
	if scaled > maxLootRate {
		scaled = maxLootRate
	}
	return scaled
}
