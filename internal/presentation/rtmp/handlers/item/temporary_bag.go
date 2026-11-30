// Open-sourced by BaoLT

// Temporary bag RPCs (client TemporaryBagPanel, "Túi tạm thời"): addSingleItemToBag(index) claims the entry at that
// 0-based list position, addAllToBag claims every entry until the bag is full. Each claimed item is pushed with
// onAddCharactorSlot and the remaining list is re-sent as warnTemporaryBag. NewTemporaryBagNotifier is wired in
// main.go so loot parked by appitem.Service.AddItemOrTemporary reaches the online player immediately.
package item

import (
	"errors"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

const temporaryBagFullMessage = "Túi đồ đã đầy, hãy dọn bớt rồi nhận lại."

func (h *Handler) AddSingleItemToBag(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	index, ok := parseFlexibleInt64(args[0])
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}

	added, remaining, err := h.itemService.ClaimTemporaryBagItem(ctx.Context, characterID, int(index))
	h.sendTemporaryBagClaim(ctx, claimedList(added), remaining, err)
	return nil, nil
}

func (h *Handler) AddAllToBag(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	claimed, remaining, err := h.itemService.ClaimAllTemporaryBag(ctx.Context, characterID)
	h.sendTemporaryBagClaim(ctx, claimed, remaining, err)
	return nil, nil
}

func claimedList(it *domainitem.Item) []*domainitem.Item {
	if it == nil {
		return nil
	}
	return []*domainitem.Item{it}
}

func (h *Handler) sendTemporaryBagClaim(ctx *rtmp.RPCContext, claimed []*domainitem.Item, remaining []appitem.TemporaryBagEntry, err error) {
	if ctx.Connection == nil {
		return
	}
	for _, it := range claimed {
		ctx.Connection.SendCallback("onAddCharactorSlot", h.itemDTO(it))
	}
	if err != nil && errors.Is(err, pkgerrors.ErrInventoryFull) {
		ctx.Connection.SendCallback("onSystemMidMsgOrNote", temporaryBagFullMessage)
	}
	ctx.Connection.SendCallback("warnTemporaryBag", appitem.TemporaryBagPayload(remaining))
}

func NewTemporaryBagNotifier(server *rtmp.Server) appitem.TemporaryBagNotifier {
	return func(charID int64, entries []appitem.TemporaryBagEntry) {
		if server == nil {
			return
		}
		conn := server.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
		if conn == nil {
			return
		}
		_ = conn.SendCallback("warnTemporaryBag", appitem.TemporaryBagPayload(entries))
	}
}
