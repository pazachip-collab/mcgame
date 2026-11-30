// Open-sourced by BaoLT

// Reward-point (exPoint) system shop purchases must spend ExPoint and leave Honor untouched.
package shop

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

const pointSlotID = 9001

func newPointShopService(t *testing.T, char *character.Character) (*shopService, *vipShopCharacterRepo) {
	t.Helper()

	itemRepo := newPurchaseSyncItemRepo()
	itemService := appitem.NewService(itemRepo, zap.NewNop())
	manager := newPurchaseSyncTestManager(t, models.ItemTemplateTemplate{
		ID:       158,
		Name:     "Potion",
		StackMax: 99,
		Kind:     0,
	})
	raw, err := json.Marshal(models.ShopSlotTemplate{ID: pointSlotID, ItemID: 158, Type: 29, Point: 30})
	if err != nil {
		t.Fatalf("marshal shop slot: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableShopSlot, []json.RawMessage{raw}); err != nil {
		t.Fatalf("load shop slot: %v", err)
	}
	itemService.SetGameDataManager(manager)

	repo := newVIPShopCharacterRepo(char)
	svc := NewService().(*shopService)
	svc.SetGameDataManager(manager)
	svc.SetItemService(itemService)
	svc.SetCharacterRepository(repo)
	return svc, repo
}

func TestBuySystemItemSpendsExPointNotHonor(t *testing.T) {
	ctx := context.Background()
	svc, repo := newPointShopService(t, &character.Character{ID: 1, Name: "buyer", ExPoint: 100, Honor: 500, BagSlotNum: 10})

	res, err := svc.BuySystemItem(ctx, 1, pointSlotID, 2)
	if err != nil {
		t.Fatalf("BuySystemItem returned error: %v", err)
	}
	if res.CurrencyType != character.CurrencyExPoint || res.Cost != 60 || res.NewMoney != 40 {
		t.Fatalf("result currency=%d cost=%d newMoney=%d, want %d/60/40", res.CurrencyType, res.Cost, res.NewMoney, character.CurrencyExPoint)
	}

	saved, _ := repo.FindByID(ctx, 1)
	if saved.ExPoint != 40 || saved.Honor != 500 {
		t.Fatalf("saved ExPoint=%d Honor=%d, want 40/500", saved.ExPoint, saved.Honor)
	}
}

func TestBuySystemItemRejectsWhenExPointShort(t *testing.T) {
	ctx := context.Background()
	svc, repo := newPointShopService(t, &character.Character{ID: 1, Name: "buyer", ExPoint: 10, Honor: 500, BagSlotNum: 10})

	if _, err := svc.BuySystemItem(ctx, 1, pointSlotID, 1); err == nil {
		t.Fatalf("expected not enough points error")
	}
	saved, _ := repo.FindByID(ctx, 1)
	if saved.ExPoint != 10 || saved.Honor != 500 {
		t.Fatalf("saved ExPoint=%d Honor=%d, want 10/500", saved.ExPoint, saved.Honor)
	}
}

func TestBuySystemItemMultiSpendsExPointNotHonor(t *testing.T) {
	ctx := context.Background()
	svc, repo := newPointShopService(t, &character.Character{ID: 1, Name: "buyer", ExPoint: 100, Honor: 500, BagSlotNum: 10})

	res, err := svc.BuySystemItemMulti(ctx, 1, []PurchaseRequest{{ShopSlotID: pointSlotID, Amount: 3}})
	if err != nil {
		t.Fatalf("BuySystemItemMulti returned error: %v", err)
	}
	if res.CurrencyType != character.CurrencyExPoint || res.NewMoney != 10 {
		t.Fatalf("result currency=%d newMoney=%d, want %d/10", res.CurrencyType, res.NewMoney, character.CurrencyExPoint)
	}

	saved, _ := repo.FindByID(ctx, 1)
	if saved.ExPoint != 10 || saved.Honor != 500 {
		t.Fatalf("saved ExPoint=%d Honor=%d, want 10/500", saved.ExPoint, saved.Honor)
	}
}
