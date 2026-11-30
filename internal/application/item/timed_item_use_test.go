package item

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

const (
	testTransportSingleUse = 1036 // Tiêu Diêu Phù (t = -1)
	testTransportWeek      = 1515 // Tiêu Diêu Phù (7 ngày), t = 10080
	testTransportMonth     = 1363 // Tiêu Diêu Phù (30 Ngày), t = 43200
)

func newTimedItemTestService(t *testing.T) (*Service, *itemServiceTestRepo) {
	t.Helper()
	logger := zap.NewNop()
	repo := newItemServiceTestRepo()
	svc := NewService(repo, logger)

	manager := gamedata.NewManager(nil, logger)
	var raws []json.RawMessage
	for _, tpl := range []models.ItemTemplateTemplate{
		{ID: testTransportSingleUse, T: -1},
		{ID: testTransportWeek, T: 10080},
		{ID: testTransportMonth, T: 43200},
	} {
		raw, err := json.Marshal(tpl)
		if err != nil {
			t.Fatalf("marshal item template: %v", err)
		}
		raws = append(raws, raw)
	}
	if err := manager.GetCache().LoadTable(models.TableItemTemplate, raws); err != nil {
		t.Fatalf("load item templates: %v", err)
	}
	svc.SetGameDataManager(manager)
	return svc, repo
}

func addTimedTestItem(repo *itemServiceTestRepo, templateID, stack int, createdAt time.Time) int64 {
	id := repo.nextID
	repo.nextID++
	repo.items[id] = &domainitem.Item{
		ID:          id,
		CharacterID: 1,
		TemplateID:  templateID,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		StackCount:  stack,
		CreatedAt:   createdAt,
	}
	return id
}

var transportOrder = []int{testTransportSingleUse, testTransportMonth, testTransportWeek}

func TestUseOrConsume_TimedItemIsReusableUntilExpiry(t *testing.T) {
	svc, repo := newTimedItemTestService(t)
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	id := addTimedTestItem(repo, testTransportWeek, 1, now.Add(-24*time.Hour))

	for i := 0; i < 5; i++ {
		use, err := svc.UseOrConsumeItemByTemplateIDs(context.Background(), 1, transportOrder, now)
		if err != nil {
			t.Fatalf("use %d: %v", i, err)
		}
		if use.Item == nil || use.Item.ID != id || use.Consumed {
			t.Fatalf("use %d: want timed item %d used without consuming, got %+v", i, id, use)
		}
	}
	if it, ok := repo.items[id]; !ok || it.StackCount != 1 {
		t.Fatalf("timed item must stay in bag, got %+v", repo.items[id])
	}
}

func TestUseOrConsume_PrefersTimedOverSingleUse(t *testing.T) {
	svc, repo := newTimedItemTestService(t)
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	singleID := addTimedTestItem(repo, testTransportSingleUse, 3, now.Add(-time.Hour))
	addTimedTestItem(repo, testTransportMonth, 1, now.Add(-time.Hour))
	weekID := addTimedTestItem(repo, testTransportWeek, 1, now.Add(-time.Hour))

	use, err := svc.UseOrConsumeItemByTemplateIDs(context.Background(), 1, transportOrder, now)
	if err != nil {
		t.Fatal(err)
	}
	if use.Item == nil || use.Item.ID != weekID || use.Consumed {
		t.Fatalf("want the soonest-expiring timed item %d, got %+v", weekID, use)
	}
	if repo.items[singleID].StackCount != 3 {
		t.Fatalf("single-use stack must be untouched, got %d", repo.items[singleID].StackCount)
	}
}

func TestUseOrConsume_ExpiredTimedItemIsRemovedAndSingleUseConsumed(t *testing.T) {
	svc, repo := newTimedItemTestService(t)
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	expiredID := addTimedTestItem(repo, testTransportWeek, 1, now.Add(-8*24*time.Hour))
	singleID := addTimedTestItem(repo, testTransportSingleUse, 2, now.Add(-time.Hour))

	use, err := svc.UseOrConsumeItemByTemplateIDs(context.Background(), 1, transportOrder, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(use.Expired) != 1 || use.Expired[0].ID != expiredID {
		t.Fatalf("want expired item %d reported, got %+v", expiredID, use.Expired)
	}
	if _, ok := repo.items[expiredID]; ok {
		t.Fatal("expired item must be deleted")
	}
	if use.Item == nil || use.Item.ID != singleID || !use.Consumed {
		t.Fatalf("want single-use item consumed, got %+v", use)
	}
	if repo.items[singleID].StackCount != 1 {
		t.Fatalf("want stack 1 after consuming, got %d", repo.items[singleID].StackCount)
	}
}

func TestUseOrConsume_NothingUsable(t *testing.T) {
	svc, repo := newTimedItemTestService(t)
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	addTimedTestItem(repo, testTransportMonth, 1, now.Add(-31*24*time.Hour))

	use, err := svc.UseOrConsumeItemByTemplateIDs(context.Background(), 1, transportOrder, now)
	if err != nil {
		t.Fatal(err)
	}
	if use.Item != nil {
		t.Fatalf("want no item, got %+v", use.Item)
	}
	if len(use.Expired) != 1 {
		t.Fatalf("want 1 expired item, got %d", len(use.Expired))
	}
}
