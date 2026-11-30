// Open-sourced by BaoLT

// Temporary bag ("Túi tạm thời", client TemporaryBagPanel): loot that does not fit because the bag has no free slot
// is parked here in memory instead of being lost. The client lists it from warnTemporaryBag entries {ti, ii, n, q}
// (ti = template table: 19 equipment, 29 item); double-click sends addSingleItemToBag(index) with the 0-based list
// position and "Nhận toàn bộ" sends addAllToBag. Claims go through AddItemWithBindAndColor, so they stack normally and
// stop at the first item that still does not fit. Like the original game, the list is not persisted.
package item

import (
	"context"
	"errors"
	"sync"

	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	temporaryBagTableItem      = 29
	temporaryBagTableEquipment = 19
	temporaryBagMaxEntries     = 30
)

type TemporaryBagEntry struct {
	TemplateID int
	ItemType   domainitem.ItemType
	Count      int
	Quality    int
	ColorCode  int
	Bound      bool
}

type TemporaryBagNotifier func(charID int64, entries []TemporaryBagEntry)

type temporaryBagStore struct {
	mu       sync.Mutex
	byChar   map[int64][]TemporaryBagEntry
	notifier TemporaryBagNotifier
}

func (s *Service) tempBag() *temporaryBagStore {
	store := &s.temporaryBag
	store.mu.Lock()
	if store.byChar == nil {
		store.byChar = make(map[int64][]TemporaryBagEntry)
	}
	store.mu.Unlock()
	return store
}

func (s *Service) SetTemporaryBagNotifier(notifier TemporaryBagNotifier) {
	store := s.tempBag()
	store.mu.Lock()
	store.notifier = notifier
	store.mu.Unlock()
}

func (s *Service) TemporaryBag(charID int64) []TemporaryBagEntry {
	store := s.tempBag()
	store.mu.Lock()
	defer store.mu.Unlock()
	return append([]TemporaryBagEntry(nil), store.byChar[charID]...)
}

func (s *Service) pushTemporaryBag(charID int64, entry TemporaryBagEntry) bool {
	store := s.tempBag()
	store.mu.Lock()
	if len(store.byChar[charID]) >= temporaryBagMaxEntries {
		store.mu.Unlock()
		return false
	}
	store.byChar[charID] = append(store.byChar[charID], entry)
	snapshot := append([]TemporaryBagEntry(nil), store.byChar[charID]...)
	notifier := store.notifier
	store.mu.Unlock()
	if notifier != nil {
		notifier(charID, snapshot)
	}
	return true
}

func (s *Service) bagHasFreeSlot(ctx context.Context, charID int64) bool {
	if s.itemRepo == nil {
		return true
	}
	_, err := s.itemRepo.FindFirstEmptySlot(ctx, charID, domainitem.SlotTypeBag, s.getMaxSlots(ctx, charID, domainitem.SlotTypeBag))
	return !errors.Is(err, pkgerrors.ErrInventoryFull)
}

func (s *Service) AddItemOrTemporary(ctx context.Context, charID int64, templateID int, itemType domainitem.ItemType, count int, bound bool, colorCode, quality int) (*domainitem.Item, bool, error) {
	if s.bagHasFreeSlot(ctx, charID) {
		added, err := s.AddItemWithBindAndColor(ctx, charID, templateID, itemType, count, bound, colorCode)
		if err == nil || !errors.Is(err, pkgerrors.ErrInventoryFull) {
			return added, false, err
		}
	}
	entry := TemporaryBagEntry{TemplateID: templateID, ItemType: itemType, Count: count, Quality: quality, ColorCode: colorCode, Bound: bound}
	if !s.pushTemporaryBag(charID, entry) {
		return nil, false, pkgerrors.ErrInventoryFull
	}
	return nil, true, nil
}

func (s *Service) ClaimTemporaryBagItem(ctx context.Context, charID int64, index int) (*domainitem.Item, []TemporaryBagEntry, error) {
	store := s.tempBag()
	store.mu.Lock()
	entries := store.byChar[charID]
	if index < 0 || index >= len(entries) {
		store.mu.Unlock()
		return nil, s.TemporaryBag(charID), pkgerrors.ErrItemNotFound
	}
	entry := entries[index]
	store.mu.Unlock()

	added, err := s.AddItemWithBindAndColor(ctx, charID, entry.TemplateID, entry.ItemType, entry.Count, entry.Bound, entry.ColorCode)
	if err != nil {
		return nil, s.TemporaryBag(charID), err
	}

	store.mu.Lock()
	current := store.byChar[charID]
	for i := range current {
		if current[i] == entry {
			store.byChar[charID] = append(current[:i:i], current[i+1:]...)
			break
		}
	}
	store.mu.Unlock()
	return added, s.TemporaryBag(charID), nil
}

func (s *Service) ClaimAllTemporaryBag(ctx context.Context, charID int64) ([]*domainitem.Item, []TemporaryBagEntry, error) {
	claimed := make([]*domainitem.Item, 0)
	for len(s.TemporaryBag(charID)) > 0 {
		added, _, err := s.ClaimTemporaryBagItem(ctx, charID, 0)
		if err != nil {
			return claimed, s.TemporaryBag(charID), err
		}
		if added != nil {
			claimed = append(claimed, added)
		}
	}
	return claimed, nil, nil
}

func TemporaryBagPayload(entries []TemporaryBagEntry) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(entries))
	for idx, e := range entries {
		table := temporaryBagTableItem
		if e.ItemType == domainitem.ItemTypeEquipment {
			table = temporaryBagTableEquipment
		}
		binded := 0
		if e.Bound {
			binded = 1
		}
		out = append(out, map[string]interface{}{
			"idx":      idx,
			"ti":       table,
			"ii":       e.TemplateID,
			"n":        e.Count,
			"q":        e.Quality,
			"itemType": table,
			"itemId":   e.TemplateID,
			"stackNum": e.Count,
			"quality":  e.Quality,
			"binded":   binded,
		})
	}
	return out
}
