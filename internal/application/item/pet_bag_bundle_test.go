// Open-sourced by BaoLT

package item

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func newPetBagBundleTestService(t *testing.T, bag models.ItemTemplateTemplate, creatures []models.CreatureTemplate, items []models.ItemTemplateTemplate) (*Service, *itemServiceTestRepo, *awardEffectTestPetService, *domainitem.Item) {
	t.Helper()
	logger := zap.NewNop()
	repo := newItemServiceTestRepo()
	svc := NewService(repo, logger)
	manager := gamedata.NewManager(nil, logger)
	loadItemTemplate(t, manager, bag)
	for _, it := range items {
		loadItemTemplate(t, manager, it)
	}
	for _, c := range creatures {
		loadCreatureTemplate(t, manager, c)
	}
	svc.SetGameDataManager(manager)
	petService := &awardEffectTestPetService{}
	svc.SetPetService(petService)

	bagItem := &domainitem.Item{
		ID:          40,
		CharacterID: 1,
		TemplateID:  int(bag.ID),
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   0,
		StackCount:  1,
	}
	repo.items[bagItem.ID] = bagItem
	return svc, repo, petService, bagItem
}

func TestUseItem_PetBagShortNamePassesQuality(t *testing.T) {
	svc, repo, petService, bagItem := newPetBagBundleTestService(t,
		models.ItemTemplateTemplate{ID: 5937, Name: "Túi Quà Đại Thánh", Type: 550, UseType: 1,
			Description: "Chứa pet Đại Thánh phẩm chất 1.5\n(Cấp độ mang theo cấp 50)\nXác suất nhận 1 Quả Đào Ngàn Năm"},
		[]models.CreatureTemplate{{ID: 2145, Name: "Đại Thánh Chí Tôn"}, {ID: 2146, Name: "Đại Thánh Chí Tôn【Tiến Hóa】"}},
		[]models.ItemTemplateTemplate{{ID: 5938, Name: "Quả Đào Ngàn Năm", Type: 550, UseType: 1, StackMax: 99}},
	)

	_, _, err := svc.UseItem(context.Background(), &domainchar.Character{ID: 1, Level: 60}, bagItem.ID, nil)
	if err != nil {
		t.Fatalf("UseItem() error = %v", err)
	}
	if len(petService.templateIDs) != 1 || petService.templateIDs[0] != 2145 {
		t.Fatalf("contracted pets = %v, want [2145]", petService.templateIDs)
	}
	if petService.awardQuality != 1.5 {
		t.Fatalf("pet quality = %v, want 1.5", petService.awardQuality)
	}
	if _, ok := repo.items[bagItem.ID]; ok {
		t.Fatalf("expected bag to be consumed")
	}
}

func TestParsePetBagBundledItems_ChanceAndBundle(t *testing.T) {
	manager := gamedata.NewManager(nil, zap.NewNop())
	loadItemTemplate(t, manager, models.ItemTemplateTemplate{ID: 5938, Name: "Quả Đào Ngàn Năm", Type: 550, UseType: 1})
	loadItemTemplate(t, manager, models.ItemTemplateTemplate{ID: 3014, Name: "Nội Đơn Tinh Linh", Type: 507, UseType: 1})

	got := parsePetBagBundledItems("Chứa pet Đại Thánh phẩm chất 1.5\n(Cấp độ mang theo cấp 50)\nXác suất nhận 1 Quả Đào Ngàn Năm", manager)
	if len(got) != 1 || got[0].TemplateID != 5938 || got[0].Count != 1 || !got[0].Chance {
		t.Fatalf("5937 bundle = %+v, want one chance row for 5938", got)
	}

	got = parsePetBagBundledItems("Chứa 12 pet Dứa Mật phẩm chất 1.5, \\n 1 Nội Đơn Tinh Linh", manager)
	if len(got) != 1 || got[0].TemplateID != 3014 || got[0].Count != 1 || got[0].Chance {
		t.Fatalf("3576 bundle = %+v, want one guaranteed 3014", got)
	}

	got = parsePetBagBundledItems("Gồm 12 pet Camy 1.5 và 1 Nội Đơn Tinh Linh", manager)
	if len(got) != 1 || got[0].TemplateID != 3014 {
		t.Fatalf("3314 bundle = %+v, want 3014", got)
	}
}

func TestUseItem_PetBagGrantsBundledItem(t *testing.T) {
	svc, repo, petService, bagItem := newPetBagBundleTestService(t,
		models.ItemTemplateTemplate{ID: 3355, Name: "Túi Quà Hải Vương", Type: 550, UseType: 1,
			Description: "Bên trong chứa 12 pet Loni và 1 Nội Đơn Tinh Linh"},
		[]models.CreatureTemplate{{ID: 1151, Name: "Loni"}},
		[]models.ItemTemplateTemplate{{ID: 3014, Name: "Nội Đơn Tinh Linh", Type: 507, UseType: 1, StackMax: 99}},
	)

	_, result, err := svc.UseItem(context.Background(), &domainchar.Character{ID: 1, Level: 60}, bagItem.ID, nil)
	if err != nil {
		t.Fatalf("UseItem() error = %v", err)
	}
	if len(petService.templateIDs) != 12 {
		t.Fatalf("contracted %d pets, want 12", len(petService.templateIDs))
	}
	found := false
	for _, it := range repo.items {
		if it.TemplateID == 3014 && it.StackCount == 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected Nội Đơn Tinh Linh in bag, result = %v", result)
	}
}

func TestUseItem_PetBagUnknownContentsKeepsItem(t *testing.T) {
	cases := []struct {
		name      string
		bag       models.ItemTemplateTemplate
		creatures []models.CreatureTemplate
	}{
		{
			name: "item-only bag mentioning pet",
			bag: models.ItemTemplateTemplate{ID: 5181, Name: "Túi Quà Phù Văn Debuff Chính Xác Cam (Pet)", Type: 550, UseType: 1,
				Description: "Mở nhận 1  Phù Văn Debuff Chính Xác Cam (Pet)"},
		},
		{
			name: "pet in bag name only",
			bag: models.ItemTemplateTemplate{ID: 6677, Name: "Túi Thời Quang Pet Jery(72h)", Type: 550, UseType: 1,
				Description: "Mở có thể nhận Túi Quà Jery Xanh Dương*4"},
			creatures: []models.CreatureTemplate{{ID: 2273, Name: "Jery"}},
		},
		{
			name: "one listed pet is unknown",
			bag: models.ItemTemplateTemplate{ID: 6808, Name: "Túi Pet Thần Thú", Type: 550, UseType: 1,
				Description: "Trong túi có 3 pet Jery, 3 pet Khổng Tước xanh dương"},
			creatures: []models.CreatureTemplate{{ID: 2273, Name: "Jery"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, repo, petService, bagItem := newPetBagBundleTestService(t, tc.bag, tc.creatures, nil)
			_, _, err := svc.UseItem(context.Background(), &domainchar.Character{ID: 1, Level: 60}, bagItem.ID, nil)
			if !pkgerrors.Is(err, pkgerrors.ErrBagContentsUnknown) {
				t.Fatalf("UseItem() error = %v, want ErrBagContentsUnknown", err)
			}
			if !pkgerrors.Is(err, pkgerrors.ErrCannotUseItem) {
				t.Fatalf("ErrBagContentsUnknown should wrap ErrCannotUseItem")
			}
			if petService.contractCalls != 0 {
				t.Fatalf("expected no pets contracted, got %v", petService.templateIDs)
			}
			if it, ok := repo.items[bagItem.ID]; !ok || it.StackCount != 1 {
				t.Fatalf("expected bag to stay in inventory")
			}
		})
	}
}

func TestAwardPicker_ChanceRows(t *testing.T) {
	awards := []*models.ItemAwardTemplate{
		{ID: 1, ItemID: 5937, AwardID: 2145, Type: 12, Count: 1, Rate: 100, Quality: 1.5, Payload: map[string]interface{}{"guaranteed": true}},
		{ID: 2, ItemID: 5937, AwardID: 5938, Type: 29, Count: 1, Rate: 20, Payload: map[string]interface{}{"chance": float64(20)}},
	}

	hit := newAwardPicker(func(minValue, maxValue int) int { return 20 }, nil).Pick(5937, awards)
	if len(hit) != 2 {
		t.Fatalf("roll 20 picked %d rows, want 2", len(hit))
	}

	miss := newAwardPicker(func(minValue, maxValue int) int { return 21 }, nil).Pick(5937, awards)
	if len(miss) != 1 || int(miss[0].AwardID) != 2145 {
		t.Fatalf("roll 21 picked %v, want only the pet", miss)
	}
}
