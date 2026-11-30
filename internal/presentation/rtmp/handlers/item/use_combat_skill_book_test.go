// Open-sourced by BaoLT

package item

import (
	"encoding/json"
	"testing"

	appskill "mcgame-server/internal/application/skill"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap/zaptest"
)

const testViemBaoBookTemplateID = 121

func TestItemHandlerUseItemCombatSkillBookLearnsSkill(t *testing.T) {
	char := &domainchar.Character{ID: 1, Name: "tester", ClassID: 4, Level: 50}
	handler, ctx, skillService, book := buildCombatSkillBookTest(t, char)

	resp, err := handler.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(book.ID)})
	if err != nil {
		t.Fatalf("UseItem() error = %v", err)
	}
	result, ok := resp.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map response, got %T (%#v)", resp, resp)
	}
	if success, _ := result["success"].(bool); !success {
		t.Fatalf("expected success=true, got %#v", result)
	}

	learned, err := skillService.GetSkill(ctx.Context, char.ID, 1840)
	if err != nil {
		t.Fatalf("expected Viêm Bạo learned, got %v", err)
	}
	if learned.Level != 1 {
		t.Fatalf("expected level 1, got %d", learned.Level)
	}
	if _, err := handler.itemService.GetItemByID(ctx.Context, char.ID, book.ID); !pkgerrors.Is(err, pkgerrors.ErrItemNotFound) {
		t.Fatalf("expected book consumed, got %v", err)
	}
}

func TestItemHandlerUseItemCombatSkillBookWrongClassKeepsBook(t *testing.T) {
	char := &domainchar.Character{ID: 1, Name: "tester", ClassID: 1, Level: 50}
	handler, ctx, skillService, book := buildCombatSkillBookTest(t, char)

	if _, err := handler.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(book.ID)}); err != nil {
		t.Fatalf("UseItem() error = %v", err)
	}
	if has, _ := skillService.HasSkill(ctx.Context, char.ID, 1840); has {
		t.Fatalf("wrong class should not learn the skill")
	}
	if _, err := handler.itemService.GetItemByID(ctx.Context, char.ID, book.ID); err != nil {
		t.Fatalf("expected book kept, got %v", err)
	}
}

func buildCombatSkillBookTest(t *testing.T, char *domainchar.Character) (*Handler, *infrartmp.RPCContext, *appskill.Service, *domainitem.Item) {
	t.Helper()

	book := &domainitem.Item{
		ID:          250001,
		CharacterID: char.ID,
		TemplateID:  testViemBaoBookTemplateID,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  1,
	}
	handler, ctx := buildItemTestHandler(t, char, book)

	itemRaw := itemSkillRawJSON(t, map[string]interface{}{
		"id":        testViemBaoBookTemplateID,
		"name":      "Sách Kỹ Năng - Viêm Bạo",
		"kind":      5,
		"type":      505,
		"use_type":  1,
		"req_level": 10,
		"req_class": "|4|",
	})
	if err := handler.gameData.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{itemRaw}); err != nil {
		t.Fatalf("load book template: %v", err)
	}
	skillRaw := []json.RawMessage{
		itemSkillRawJSON(t, map[string]interface{}{"id": 1840, "name": "Viêm Bạo", "kind": 1, "use_env": 0, "level": 1, "req_level": 10, "req_class": "|4|", "code_name": "SKILL114031", "type": 4}),
		itemSkillRawJSON(t, map[string]interface{}{"id": 1841, "name": "Viêm Bạo", "kind": 1, "use_env": 0, "level": 2, "req_level": 15, "req_class": "|4|", "code_name": "SKILL114031", "type": 4}),
	}
	if err := handler.gameData.GetCache().LoadTable(models.TableSkill, skillRaw); err != nil {
		t.Fatalf("load skill templates: %v", err)
	}

	skillService := appskill.NewService(newItemSkillTestRepo(), zaptest.NewLogger(t))
	skillService.SetCharacterRepository(&itemTestCharacterRepo{char: char})
	skillService.SetGameDataManager(handler.gameData)
	handler.SetSkillService(skillService)

	return handler, ctx, skillService, book
}
