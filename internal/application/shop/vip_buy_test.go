// Open-sourced by BaoLT

// Regression tests for VIP shop purchases that fail after the slot is picked:
// not enough gold, or the item grant failing, must not leave the slot marked
// as already bought for the rest of the rotation.
package shop

import (
	"context"
	"errors"
	"testing"

	"mcgame-server/internal/domain/character"
)

func firstVIPSlotID(t *testing.T, service ShopService, charID int64) int {
	t.Helper()
	config, err := service.GetVIPShopConfig(context.Background(), charID)
	if err != nil {
		t.Fatalf("GetVIPShopConfig: %v", err)
	}
	if len(config.VIPShop) == 0 {
		t.Fatal("expected VIP shop slots")
	}
	return slotID(config.VIPShop[0]["id"])
}

func TestBuyVIPShopItem_InsufficientGoldDoesNotMarkSlotPurchased(t *testing.T) {
	char := newActiveVIPShopCharacter(7001, "poor")
	char.Gold = 1
	service := newVIPShopTestService(t, char)
	id := firstVIPSlotID(t, service, char.ID)

	for attempt := 0; attempt < 2; attempt++ {
		_, err := service.BuyVIPShopItem(context.Background(), char.ID, id, 1)
		if !errors.Is(err, ErrVIPShopInsufficientGold) {
			t.Fatalf("attempt %d: err = %v, want ErrVIPShopInsufficientGold", attempt, err)
		}
	}

	config, err := service.GetVIPShopConfig(context.Background(), char.ID)
	if err != nil {
		t.Fatalf("GetVIPShopConfig: %v", err)
	}
	for _, slot := range config.VIPShop {
		if slotID(slot["id"]) == id && slot["flag"] == true {
			t.Fatalf("slot %d shown as purchased after a failed purchase", id)
		}
	}
}

func TestBuyVIPShopItem_GrantFailureReleasesSlot(t *testing.T) {
	char := &character.Character{ID: 7002, Name: "rich", Gold: 100000}
	active := newActiveVIPShopCharacter(7002, "rich")
	char.VIPType, char.VIPExpiresAt = active.VIPType, active.VIPExpiresAt
	service := newVIPShopTestService(t, char)
	id := firstVIPSlotID(t, service, char.ID)

	for attempt := 0; attempt < 2; attempt++ {
		_, err := service.BuyVIPShopItem(context.Background(), char.ID, id, 1)
		if err == nil {
			t.Fatalf("attempt %d: expected grant failure without item service", attempt)
		}
		if errors.Is(err, ErrVIPShopSlotAlreadyPurchased) {
			t.Fatalf("attempt %d: slot locked as purchased after failed grant", attempt)
		}
	}
}
