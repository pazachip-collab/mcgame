// Open-sourced by BaoLT

// useItem follow-ups for type-500 scrolls: expansion books push their new capacity through onUPP
// (bagSlotNum / bankSlotNum / petMaxNum), and return scrolls teleport to the city's safe point after the character
// has been saved, reusing performTransport. Return scrolls and teleport books (Sách Ragnarok, Sách Dịch Chuyển Mật
// Đạo) are refused (not consumed) during battle.
package item

import (
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) returnScrollBlocked(ctx *rtmp.RPCContext, templateID int) bool {
	if _, ok := appitem.ScrollTeleportDestination(templateID); !ok || ctx.Connection == nil || !ctx.Connection.IsInBattle() {
		return false
	}
	ctx.Connection.SendCallback("onSystemMidMsgOrNote", "Không thể dịch chuyển khi đang chiến đấu.")
	return true
}

func (h *Handler) applyScrollFollowUps(ctx *rtmp.RPCContext, characterID int64, result map[string]interface{}, templateID int) {
	if result == nil || ctx.Connection == nil {
		return
	}
	if updates, ok := result["character_updates"].(map[string]interface{}); ok && len(updates) > 0 {
		ctx.Connection.SendCallback("onUPP", updates)
	}
	mapID, ok := result["teleport_map_id"].(int)
	if !ok || mapID <= 0 {
		return
	}
	if err := h.performTransport(ctx, characterID, mapID, false, templateID); err != nil {
		h.logger.Warn("UseItem: return scroll teleport failed",
			zap.Int64("character_id", characterID),
			zap.Int("map_id", mapID),
			zap.Error(err))
	}
}
