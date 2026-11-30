// Open-sourced by BaoLT

// Pet skill book eligibility rules for petBook.
// A pet's element group (hệ) is TBL_CREATURE.class_id: 1 người, 2 dã thú, 3 thực vật, 4 máy, 5 ác ma, 6 rồng, 7 boss.
// TBL_CREATURE.class_ids is a pet group (10 = evolvable divine pets, 11, 12, ...) and must not be used for hệ checks:
// Công Chúa Ác Ma has class_id 5 and class_ids 10.
// The hệ restriction lives on the book item (TBL_ITEM_TEMPLATE.req_class, e.g. "|5|" or "|1|2|3|4|5|6|").
// TBL_SKILL.cre_kind is "hệ|qLevel"; its qLevel part is still enforced, and its hệ part is only a fallback
// for books whose req_class is empty.
// petSkillBookSkillAliases maps books whose item name does not match any TBL_SKILL name to the skill they teach.
package pet

import (
	"strings"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

var petSkillBookSkillAliases = map[int]int{
	1176: 3245,
	1293: 3288,
	1320: 3308,
	1321: 3309,
	1322: 3310,
}

func (s *Service) petCanLearnSkillBook(p *domainpet.Pet, book *models.ItemTemplateTemplate, skill *models.SkillTemplate) bool {
	if p == nil || skill == nil {
		return false
	}

	requirements := parsePetSkillRequirements(skill)
	petClassID := s.petElementClassID(p)

	allowedClasses := parsePetBookReqClasses(book)
	if len(allowedClasses) > 0 {
		if !allowedClasses[petClassID] {
			return false
		}
	} else if requirements.ClassID > 0 && petClassID != requirements.ClassID {
		return false
	}

	if requirements.QLevel > 0 && s.petSkillQualityLevel(p) < requirements.QLevel {
		return false
	}

	return true
}

func parsePetBookReqClasses(book *models.ItemTemplateTemplate) map[int]bool {
	if book == nil || strings.TrimSpace(book.ReqClass) == "" {
		return nil
	}
	allowed := make(map[int]bool)
	for _, part := range strings.Split(book.ReqClass, "|") {
		if classID, ok := parsePetSkillRequirementPart(part); ok && classID > 0 {
			allowed[classID] = true
		}
	}
	if len(allowed) == 0 {
		return nil
	}
	return allowed
}

func (s *Service) petElementClassID(p *domainpet.Pet) int {
	if p != nil && p.CreatureData != nil {
		if classID, ok := parsePetSkillSlotNumber(p.CreatureData["classId"]); ok && classID > 0 {
			return classID
		}
	}
	if p != nil && s.gameDataManager != nil {
		if template := s.gameDataManager.GetCreature(int(p.TemplateID)); template != nil {
			if classID := int(template.ClassID); classID > 0 {
				return classID
			}
		}
	}
	return 0
}
