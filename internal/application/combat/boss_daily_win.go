// Open-sourced by BaoLT

// Beast Handbook (Sổ Tay Ma Thú) battle hooks.
// recordBossDailyWin marks dfd[bid] for every player character when a battle tagged with
// BossCtx.DailyBossID is won, so the quick-battle button only unlocks after a real win.
// AutoWinPVEBattle resolves a battle as an immediate player victory through the normal
// EndBattle pipeline (EXP, money, pet EXP, creature and boss loot, rate multipliers);
// the handbook quick battle (bossDailyFinishByCard) uses it to grant the same rewards.
package combat

import (
	"context"

	"go.uber.org/zap"

	"mcgame-server/internal/domain/combat"
	pkgerrors "mcgame-server/pkg/errors"
)

type BossDailyWinRecorder interface {
	RecordBossDailyWin(ctx context.Context, characterID int64, dailyBossID int) error
}

func (s *Service) SetBossDailyWinRecorder(r BossDailyWinRecorder) {
	s.bossDailyWins = r
}

func (s *Service) recordBossDailyWin(ctx context.Context, battle *combat.Battle) {
	if s.bossDailyWins == nil || battle == nil || battle.BossCtx == nil || battle.BossCtx.DailyBossID <= 0 {
		return
	}
	for _, p := range battle.GetParticipantsBySide(combat.SidePlayer) {
		if p == nil || p.EntityType != combat.ParticipantTypeCharacter {
			continue
		}
		if err := s.bossDailyWins.RecordBossDailyWin(ctx, p.EntityID, battle.BossCtx.DailyBossID); err != nil {
			s.logger.Warn("Failed to record boss daily win",
				zap.Int64("char_id", p.EntityID),
				zap.Int("daily_boss_id", battle.BossCtx.DailyBossID),
				zap.Error(err))
		}
	}
}

func (s *Service) AutoWinPVEBattle(ctx context.Context, charID int64, channelID int, npcTemplates []NPCTemplateData, bossCtx *combat.BossContext) (*combat.Battle, *combat.BattleResult, error) {
	if len(npcTemplates) == 0 {
		return nil, nil, pkgerrors.ErrInvalidInput
	}
	battle, err := s.StartPVEBattleWithMultipleEnemies(ctx, charID, 0, channelID, npcTemplates, false)
	if err != nil {
		return nil, nil, err
	}
	battle.BossCtx = bossCtx
	for _, enemy := range battle.GetParticipantsBySide(combat.SideEnemy) {
		if enemy == nil {
			continue
		}
		enemy.CurrentHP = 0
		enemy.IsAlive = false
	}
	result := s.EndBattle(ctx, battle, combat.SidePlayer)
	return battle, result, nil
}
