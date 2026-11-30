// Open-sourced by BaoLT

// Combat skill books (item type 505) are named "Sách Kỹ Năng - <skill name>".
// The Flash client learns a new combat skill by using that book, so the server
// resolves the book name to the lowest-level combat skill (kind 1) that the
// character's class may learn and creates it. Training, guild and magic weapon
// skills (use_env 3, 4, 5) have their own RPCs and are not resolved here, and
// templates whose req_class carries "@" (awakened variants) are skipped because
// ParsePipeDelimitedInts reads them as "any class".

package skill

import (
	"context"
	"errors"
	"strings"

	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	combatSkillKind     = 1
	combatSkillBookName = "Sách Kỹ Năng"
)

var ErrCombatSkillBookNotFound = errors.New("combat skill book does not match a skill")

func CombatSkillNameFromBook(bookName string) (string, bool) {
	name := strings.TrimSpace(bookName)
	if !strings.HasPrefix(name, combatSkillBookName) {
		return "", false
	}
	rest := strings.TrimSpace(strings.TrimPrefix(name, combatSkillBookName))
	if !strings.HasPrefix(rest, "-") {
		return "", false
	}
	skillName := strings.TrimSpace(strings.TrimPrefix(rest, "-"))
	if skillName == "" {
		return "", false
	}
	return skillName, true
}

func (s *Service) LearnCombatSkillByBookName(ctx context.Context, charID int64, bookName string) (*domainskill.CharacterSkill, *models.SkillTemplate, error) {
	skillName, ok := CombatSkillNameFromBook(bookName)
	if !ok {
		return nil, nil, ErrCombatSkillBookNotFound
	}

	char, err := s.requireCharacter(ctx, charID)
	if err != nil {
		return nil, nil, err
	}

	template, anyMatch := s.combatSkillTemplateByName(skillName, char.ClassID)
	if template == nil {
		if anyMatch {
			return nil, nil, pkgerrors.ErrInvalidInput
		}
		return nil, nil, ErrCombatSkillBookNotFound
	}

	learnedSkills, err := s.skillRepo.FindByCharacterID(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	if existing, _ := s.findSkillFamilyEntry(learnedSkills, template); existing != nil {
		return nil, nil, pkgerrors.ErrAlreadyExists
	}

	learned, err := s.LearnSkill(ctx, charID, int(template.ID))
	if err != nil {
		return nil, nil, err
	}
	return learned, template, nil
}

func (s *Service) combatSkillTemplateByName(skillName string, classID int) (*models.SkillTemplate, bool) {
	if s.gameData == nil {
		return nil, false
	}

	var selected *models.SkillTemplate
	anyMatch := false
	for _, template := range s.gameData.GetAllSkills() {
		if template == nil || int(template.Kind) != combatSkillKind {
			continue
		}
		if strings.TrimSpace(template.Name) != skillName || strings.Contains(template.ReqClass, "@") {
			continue
		}
		switch int(template.UseEnv) {
		case 3, 4, 5:
			continue
		}
		anyMatch = true
		if !skillTemplateAllowsClass(template, classID) {
			continue
		}
		if selected == nil || skillTemplateLevel(template) < skillTemplateLevel(selected) ||
			(skillTemplateLevel(template) == skillTemplateLevel(selected) && template.ID < selected.ID) {
			selected = template
		}
	}
	return selected, anyMatch
}
