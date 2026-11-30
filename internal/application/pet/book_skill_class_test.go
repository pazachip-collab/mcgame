// Open-sourced by BaoLT

package pet

import (
	"context"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"

	"go.uber.org/zap"
)

func newDemonPrincessBookTest(t *testing.T, bookTemplateID int) (*Service, *openSkillPetRepo) {
	t.Helper()
	petRepo := &openSkillPetRepo{
		pets: map[int64]*domainpet.Pet{
			7220: {
				ID:              7220,
				CharacterID:     1,
				TemplateID:      722,
				Level:           1,
				AptStrength:     10,
				AptAgility:      10,
				AptStamina:      10,
				AptIntelligence: 10,
				AptEnergy:       10,
				GrowRate:        1,
				CreatureData: map[string]interface{}{
					"classId":  "5",
					"classIds": "10",
					"qLevel":   "3",
				},
				Property: map[string]interface{}{},
			},
		},
	}
	itemRepo := &bookSkillItemRepo{
		items: map[int64]*domainitem.Item{
			9100: {ID: 9100, CharacterID: 1, TemplateID: bookTemplateID, StackCount: 1},
		},
	}
	service := NewService(petRepo, zap.NewNop())
	service.SetItemRepository(itemRepo)
	service.SetGameDataManager(newPetSkillBookGameData(t))
	return service, petRepo
}

func TestLearnSkillFromBookDemonPrincessLearnsDemonBook(t *testing.T) {
	service, _ := newDemonPrincessBookTest(t, 1155)
	result, err := service.LearnSkillFromBook(context.Background(), 1, 7220, 9100)
	if err != nil {
		t.Fatalf("LearnSkillFromBook() error = %v", err)
	}
	if result.SkillID != 2807 {
		t.Fatalf("LearnSkillFromBook() skillID = %d, want 2807", result.SkillID)
	}
}

func TestLearnSkillFromBookDemonPrincessLearnsAllClassPassiveBook(t *testing.T) {
	service, _ := newDemonPrincessBookTest(t, 3216)
	result, err := service.LearnSkillFromBook(context.Background(), 1, 7220, 9100)
	if err != nil {
		t.Fatalf("LearnSkillFromBook() error = %v", err)
	}
	if result.SkillID != 5527 {
		t.Fatalf("LearnSkillFromBook() skillID = %d, want 5527", result.SkillID)
	}
}

func TestLearnSkillFromBookResolvesRenamedBook(t *testing.T) {
	service, _ := newDemonPrincessBookTest(t, 1293)
	result, err := service.LearnSkillFromBook(context.Background(), 1, 7220, 9100)
	if err != nil {
		t.Fatalf("LearnSkillFromBook() error = %v", err)
	}
	if result.SkillID != 3288 {
		t.Fatalf("LearnSkillFromBook() skillID = %d, want 3288", result.SkillID)
	}
}
