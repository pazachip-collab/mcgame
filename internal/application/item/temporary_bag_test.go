package item

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func fillTestBag(t *testing.T, repo *itemServiceTestRepo, charID int64) {
	t.Helper()
	for i := 0; i < domainitem.DefaultBagSlots; i++ {
		it := domainitem.NewItem(charID, 9000, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, i)
		if err := repo.Create(context.Background(), it); err != nil {
			t.Fatalf("Create: %v", err)
		}
	}
}

func TestAddItemOrTemporaryParksWhenBagFullAndClaimLater(t *testing.T) {
	repo := newItemServiceTestRepo()
	svc := NewService(repo, zap.NewNop())
	fillTestBag(t, repo, 1)

	var notified []TemporaryBagEntry
	svc.SetTemporaryBagNotifier(func(charID int64, entries []TemporaryBagEntry) { notified = entries })

	added, parked, err := svc.AddItemOrTemporary(context.Background(), 1, 777, domainitem.ItemTypeConsumable, 3, false, 0, 2)
	if err != nil || !parked || added != nil {
		t.Fatalf("AddItemOrTemporary = %v, %v, %v; want parked", added, parked, err)
	}
	if len(notified) != 1 || notified[0].TemplateID != 777 || notified[0].Count != 3 {
		t.Fatalf("notified = %+v", notified)
	}

	if _, _, err := svc.ClaimTemporaryBagItem(context.Background(), 1, 0); err == nil {
		t.Fatal("claim with full bag should fail")
	}
	if got := len(svc.TemporaryBag(1)); got != 1 {
		t.Fatalf("entry lost after failed claim, len = %d", got)
	}

	for id, it := range repo.items {
		if it.SlotIndex < 3 {
			delete(repo.items, id)
		}
	}
	claimed, remaining, err := svc.ClaimTemporaryBagItem(context.Background(), 1, 0)
	if err != nil || claimed == nil || claimed.TemplateID != 777 {
		t.Fatalf("claim = %+v, %v", claimed, err)
	}
	if len(remaining) != 0 {
		t.Fatalf("remaining = %+v", remaining)
	}
}

func TestAddItemOrTemporaryUsesBagWhenFree(t *testing.T) {
	repo := newItemServiceTestRepo()
	svc := NewService(repo, zap.NewNop())
	added, parked, err := svc.AddItemOrTemporary(context.Background(), 1, 777, domainitem.ItemTypeConsumable, 1, false, 0, 0)
	if err != nil || parked || added == nil {
		t.Fatalf("AddItemOrTemporary = %v, %v, %v", added, parked, err)
	}
	if len(svc.TemporaryBag(1)) != 0 {
		t.Fatal("temporary bag should stay empty")
	}
}

func TestTemporaryBagPayloadUsesClientKeys(t *testing.T) {
	payload := TemporaryBagPayload([]TemporaryBagEntry{
		{TemplateID: 5, ItemType: domainitem.ItemTypeConsumable, Count: 2, Quality: 1},
		{TemplateID: 1002, ItemType: domainitem.ItemTypeEquipment, Count: 1, Quality: 4, Bound: true},
	})
	if payload[0]["ti"] != 29 || payload[0]["ii"] != 5 || payload[0]["n"] != 2 || payload[0]["idx"] != 0 {
		t.Fatalf("item payload = %+v", payload[0])
	}
	if payload[1]["ti"] != 19 || payload[1]["q"] != 4 || payload[1]["binded"] != 1 {
		t.Fatalf("equipment payload = %+v", payload[1])
	}
}

func TestScrollEffectExpansionBooks(t *testing.T) {
	h := &scrollEffectHandler{}
	char := &domainchar.Character{}
	char.SetBagSlotNum(1)
	char.SetBankSlotNum(5)
	char.PetMaxNum = 10

	res, _ := h.Apply(context.Background(), nil, char, nil, &models.ItemTemplateTemplate{ID: 325, Type: 500})
	if !res.ConsumeItem || char.BagSlotNum != 2 || res.CharacterUpdates["bagSlotNum"] != 2 {
		t.Fatalf("bag book: consume=%v bag=%d updates=%v", res.ConsumeItem, char.BagSlotNum, res.CharacterUpdates)
	}

	res, _ = h.Apply(context.Background(), nil, char, nil, &models.ItemTemplateTemplate{ID: 324, Type: 500})
	if res.ConsumeItem || char.BankSlotNum != 5 || res.Message == "" {
		t.Fatalf("maxed bank book: consume=%v bank=%d msg=%q", res.ConsumeItem, char.BankSlotNum, res.Message)
	}

	res, _ = h.Apply(context.Background(), nil, char, nil, &models.ItemTemplateTemplate{ID: 326, Type: 500})
	if !res.ConsumeItem || char.PetMaxNum != 11 || res.CharacterUpdates["petMaxNum"] != 11 {
		t.Fatalf("pet bag book: consume=%v pets=%d updates=%v", res.ConsumeItem, char.PetMaxNum, res.CharacterUpdates)
	}

	res, _ = h.Apply(context.Background(), nil, char, nil, &models.ItemTemplateTemplate{ID: 2092, Type: 500})
	if res.ConsumeItem {
		t.Fatal("pet bank book must not be consumed")
	}
}

func TestScrollEffectReturnScrolls(t *testing.T) {
	h := &scrollEffectHandler{}
	cases := map[int]int{3: 1, 286: 9, 287: 10, 717: 31, 716: 38, 712: 12}
	for tid, want := range cases {
		res, _ := h.Apply(context.Background(), nil, &domainchar.Character{}, nil, &models.ItemTemplateTemplate{ID: int64(tid), Type: 500})
		if res.TeleportMapID != want || !res.ConsumeItem {
			t.Fatalf("scroll %d: map=%d consume=%v, want map %d", tid, res.TeleportMapID, res.ConsumeItem, want)
		}
	}
}
