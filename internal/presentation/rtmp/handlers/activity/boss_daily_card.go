// Open-sourced by BaoLT

// Beast Handbook quick battle (bossDailyFinishByCard).
// Requires a win against the boss today (dfd), consumes one attempt and one
// Phiếu Chiến Đấu Nhanh Sổ Tay Ma Thú (item 7012), then resolves the boss battle as an
// immediate win so EXP, money, pet EXP and loot follow the normal battle pipeline.
// The client calls with a null responder, so results are shown through callbacks:
// onRedMsg on failure, reward callbacks via BattleRewardDeliverer, then a panel refresh.
package activity

import (
	"context"
	"errors"

	appactivity "mcgame-server/internal/application/activity"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	bossDailyQuickTicketTID     = 7012
	bossDailyMsgNotDefeated     = "Cần đánh thắng một lần mới dùng được chức năng chiến đấu nhanh"
	bossDailyMsgNoTicket        = "Không đủ Vé chiến đấu nhanh Sổ Tay Ma Thú"
	bossDailyMsgNoAttempts      = "Đã hết lượt khiêu chiến BOSS này hôm nay"
	bossDailyMsgQuickFailed     = "Chiến đấu nhanh thất bại, vui lòng thử lại"
	bossDailyMsgQuickSuccessful = "Chiến đấu nhanh thành công!"
)

type BattleRewardDeliverer interface {
	DeliverBattleRewards(ctx *rtmp.RPCContext, battle *combatdomain.Battle)
}

func (h *Handler) SetBattleRewardDeliverer(d BattleRewardDeliverer) {
	h.battleRewards = d
}

func (h *Handler) bossDailyBossContext(bossID int) *combatdomain.BossContext {
	bossCtx := &combatdomain.BossContext{Source: "daily", DailyBossID: bossID}
	if h.bossDailyService == nil {
		return bossCtx
	}
	if scheduleNID, tier, ok := h.bossDailyService.ResolveBossNIDByDailyID(context.Background(), bossID); ok {
		bossCtx.BossNID = scheduleNID
		bossCtx.Tier = tier
	}
	return bossCtx
}

func (h *Handler) BossDailyFinishByCard(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "BossDailyFinishByCard")
	if err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidInput
	}
	bossID, ok := parseIntArg(args[0])
	if !ok {
		return nil, pkgerrors.ErrInvalidInput
	}
	if h.bossDailyService == nil || h.combatService == nil || h.itemService == nil {
		return nil, errors.New("boss daily quick battle not available")
	}

	validation, err := h.bossDailyService.ValidateBossDailyFinishByCard(ctx.Context, characterID, bossID)
	if err != nil {
		msg := bossDailyMsgNoAttempts
		if errors.Is(err, appactivity.ErrBossDailyNotDefeated) {
			msg = bossDailyMsgNotDefeated
		}
		h.sendBossDailyMsg(ctx, "onRedMsg", msg)
		h.logger.Info("BossDailyFinishByCard: rejected",
			zap.Int64("character_id", characterID),
			zap.Int("boss_id", bossID),
			zap.Error(err))
		return map[string]interface{}{"result": 1}, nil
	}

	ticket, err := h.itemService.GetItemByTemplateID(ctx.Context, characterID, bossDailyQuickTicketTID)
	if err != nil || ticket == nil {
		h.sendBossDailyMsg(ctx, "onRedMsg", bossDailyMsgNoTicket)
		return map[string]interface{}{"result": 1}, nil
	}

	enemyTemplates := h.buildBossDailyEnemyTemplates(bossID)
	channelID := 0
	if ctx.Connection != nil {
		channelID = ctx.Connection.GetChannelID()
	}
	battle, _, err := h.combatService.AutoWinPVEBattle(ctx.Context, characterID, channelID, enemyTemplates, h.bossDailyBossContext(bossID))
	if err != nil {
		h.logger.Warn("BossDailyFinishByCard: auto battle failed",
			zap.Int64("character_id", characterID),
			zap.Int("boss_id", bossID),
			zap.Error(err))
		h.sendBossDailyMsg(ctx, "onRedMsg", bossDailyMsgQuickFailed)
		return map[string]interface{}{"result": 1}, nil
	}
	h.combatService.AckBattleCleanup(battle.ID, characterID)

	h.consumeBossDailyTicket(ctx, characterID, ticket.ID)

	if err := h.bossDailyService.CommitBossDailyState(ctx.Context, characterID, validation.State); err != nil {
		h.logger.Error("BossDailyFinishByCard: failed to commit boss daily state",
			zap.Int64("character_id", characterID),
			zap.Int("boss_id", bossID),
			zap.Error(err))
	}

	if h.battleRewards != nil {
		h.battleRewards.DeliverBattleRewards(ctx, battle)
	}
	h.sendBossDailyMsg(ctx, "onBlueMsg", bossDailyMsgQuickSuccessful)
	h.refreshBossDailyPanel(ctx, characterID)

	h.logger.Info("BossDailyFinishByCard: quick battle finished",
		zap.Int64("character_id", characterID),
		zap.Int("boss_id", bossID),
		zap.String("battle_id", battle.ID))

	return map[string]interface{}{"result": 0}, nil
}

func (h *Handler) consumeBossDailyTicket(ctx *rtmp.RPCContext, characterID, ticketID int64) {
	updated, deleted, err := h.itemService.ConsumeItemStackByID(ctx.Context, characterID, ticketID, 1)
	if err != nil || updated == nil {
		h.logger.Error("BossDailyFinishByCard: failed to consume ticket",
			zap.Int64("character_id", characterID),
			zap.Int64("item_id", ticketID),
			zap.Error(err))
		return
	}
	if ctx.Connection == nil {
		return
	}
	if deleted {
		_ = ctx.Connection.SendCallback("onDelCharactorSlot", float64(updated.ID), updated.CalculateSID())
		return
	}
	_ = ctx.Connection.SendCallback("onAddCharactorSlot", updated.ToDTO())
}

func (h *Handler) refreshBossDailyPanel(ctx *rtmp.RPCContext, characterID int64) {
	if ctx.Connection == nil {
		return
	}
	payload, err := h.bossDailyService.GetBossDailyData(ctx.Context, characterID)
	if err != nil {
		return
	}
	_ = ctx.Connection.SendCallback("onOpenBossDailyPanel", payload)
}

func (h *Handler) sendBossDailyMsg(ctx *rtmp.RPCContext, method, msg string) {
	if ctx.Connection == nil {
		return
	}
	_ = ctx.Connection.SendCallback(method, msg)
}
