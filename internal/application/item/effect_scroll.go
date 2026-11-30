// Open-sourced by BaoLT

// Type-500 scroll effects. Expansion books raise the character's capacity: 325 Sách Mở Rộng Túi Đồ adds one 30-slot
// bag page (max 7), 324 Sách Mở Rộng Kho adds one bank page (max 5), 326 Sách Mở Rộng Túi Đựng Pet adds one pet slot
// (max 84, per the item text). The new counts go back to the client through onUPP (CharacterUpdates). Return scrolls
// ("Hồi Phù") set TeleportMapID and the RTMP handler moves the player to that map's safe point after the character is
// saved. A book or scroll that cannot apply (capacity already maxed, 2092 pet-bank book which has no server feature,
// used during battle) is not consumed. The remaining type-500 items are handled in effect_scroll_extra.go.
package item

import (
	"context"
	"fmt"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	itemBankExpansionBook   = 324
	itemBagExpansionBook    = 325
	itemPetBagExpansionBook = 326
	itemPetBankExpansion    = 2092

	maxBagPagesByBook  = 7
	maxBankPagesByBook = 5
	maxPetSlotsByBook  = 84
)

var returnScrollDestinations = map[int]int{
	3:   1,
	286: 9,
	287: 10,
	717: 31,
	716: 38,
	711: 11,
	712: 12,
	715: 13,
	999: 25,
	713: 32,
	714: 39,
}

func ReturnScrollDestination(templateID int) (int, bool) {
	mapID, ok := returnScrollDestinations[templateID]
	return mapID, ok
}

type scrollEffectHandler struct {
	itemService *Service
}

func (h *scrollEffectHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	return int(tpl.Type) == 500
}

func (h *scrollEffectHandler) Apply(ctx context.Context, uctx *UseContext, char *character.Character, it *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	result := NewEffectResult()
	templateID := int(tpl.ID)

	if mapID, ok := ReturnScrollDestination(templateID); ok {
		result.TeleportMapID = mapID
		return result, nil
	}

	switch templateID {
	case itemBagExpansionBook:
		return applyPageExpansion(result, char.BagSlotNum, maxBagPagesByBook, "túi đồ", func(n int) {
			char.SetBagSlotNum(n)
			result.CharacterUpdates = map[string]interface{}{"bagSlotNum": char.BagSlotNum}
		}), nil
	case itemBankExpansionBook:
		return applyPageExpansion(result, char.BankSlotNum, maxBankPagesByBook, "kho", func(n int) {
			char.SetBankSlotNum(n)
			result.CharacterUpdates = map[string]interface{}{"bankSlotNum": char.BankSlotNum}
		}), nil
	case itemPetBagExpansionBook:
		char.NormalizeSlotFields()
		return applyPageExpansion(result, char.PetMaxNum, maxPetSlotsByBook, "túi pet", func(n int) {
			char.PetMaxNum = n
			char.PetSlots = n
			result.CharacterUpdates = map[string]interface{}{"petMaxNum": char.PetMaxNum}
		}), nil
	case itemPetBankExpansion:
		result.ConsumeItem = false
		result.Message = "Kho pet chưa được hỗ trợ."
		return result, nil
	}

	return h.applyExtraScroll(ctx, char, tpl, result)
}

func applyPageExpansion(result *ItemEffectResult, current, max int, label string, set func(int)) *ItemEffectResult {
	if current < 0 {
		current = 0
	}
	if current >= max {
		result.ConsumeItem = false
		result.Message = fmt.Sprintf("Sức chứa %s đã đạt tối đa.", label)
		return result
	}
	set(current + 1)
	return result
}
