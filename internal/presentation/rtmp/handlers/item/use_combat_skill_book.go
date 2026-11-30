// Open-sourced by BaoLT

// Combat skill books (item type 505, "Sách Kỹ Năng - <tên kỹ năng>"). The
// client's skill panel learns a new combat skill by calling useItem on the book,
// so UseItem must create the skill before the book is consumed. A book whose
// skill cannot be learned (wrong class, level too low, already learned) is kept.

package item

import (
	"errors"
	"strconv"

	appskill "mcgame-server/internal/application/skill"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const combatSkillBookItemType = 505

func (h *Handler) prepareCombatSkillBookUse(ctx *rtmp.RPCContext, characterID int64, item *domainitem.Item, pending *pendingBookUse) (interface{}, bool) {
	if h.gameData == nil || item == nil || pending == nil {
		return nil, false
	}
	tpl := h.gameData.GetItem(item.TemplateID)
	if tpl == nil || int(tpl.Type) != combatSkillBookItemType {
		return nil, false
	}
	if _, ok := appskill.CombatSkillNameFromBook(tpl.Name); !ok {
		return nil, false
	}
	if h.skillService == nil {
		return rtmp.ErrorToResponse(pkgerrors.ErrSystemError), true
	}

	learned, template, err := h.skillService.LearnCombatSkillByBookName(ctx.Context, characterID, tpl.Name)
	if err != nil {
		if errors.Is(err, appskill.ErrCombatSkillBookNotFound) {
			return nil, false
		}
		h.logger.Info("UseItem: combat skill book rejected",
			zap.Int64("character_id", characterID),
			zap.Int("template_id", item.TemplateID),
			zap.Error(err))
		switch {
		case pkgerrors.Is(err, pkgerrors.ErrAlreadyExists):
			_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", "Bạn đã học kỹ năng này.")
		case pkgerrors.Is(err, pkgerrors.ErrInsufficientLevel):
			_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", "Cấp độ không đủ!")
		case pkgerrors.Is(err, pkgerrors.ErrInsufficientClassRank):
			_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", "Cấp nghề nghiệp không đủ!")
		case pkgerrors.Is(err, pkgerrors.ErrSkillRequiresRebirth):
			_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", "Cần chuyển sinh để học kỹ năng này!")
		case pkgerrors.Is(err, pkgerrors.ErrInvalidInput):
			_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", "Nghề nghiệp không phù hợp!")
		default:
			return rtmp.ErrorToResponse(err), true
		}
		return nil, true
	}

	pending.combatSkillEntryID = learned.ID
	pending.combatSkillTemplateID = int(template.ID)
	pending.combatSkillName = template.Name
	return nil, false
}

func (h *Handler) sendCombatSkillLearnedUpdate(ctx *rtmp.RPCContext, char *character.Character, skillID int) {
	if ctx == nil || ctx.Connection == nil || h.skillService == nil || char == nil {
		return
	}
	skills, err := h.skillService.GetSkillsForCallback(ctx.Context, char.ID)
	if err != nil {
		h.logger.Warn("UseItem: failed to build skill callback payload",
			zap.Int64("character_id", char.ID),
			zap.Error(err))
		skills = []map[string]interface{}{}
	}
	_ = ctx.Connection.SendCallback("onSkillUpdate", skills)
	_ = ctx.Connection.SendCallback("onMWeaponSkillUpdate", skills, true)
	_ = ctx.Connection.SendCallback("onUpdateLearnedSkill", strconv.Itoa(skillID))
}
