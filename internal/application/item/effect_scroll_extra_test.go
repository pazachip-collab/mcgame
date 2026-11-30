// Open-sourced by BaoLT

package item

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func newScrollExtraTestHandler(t *testing.T) (*scrollEffectHandler, *awardEffectTestBuffService, *awardEffectTestTitleService) {
	t.Helper()
	logger := zap.NewNop()
	svc := NewService(newItemServiceTestRepo(), logger)
	manager := gamedata.NewManager(nil, logger)
	raw, err := json.Marshal(models.TitleTemplate{ID: 77, N: "Lao Động Gương Mẫu"})
	if err != nil {
		t.Fatalf("marshal title: %v", err)
	}
	if err := manager.GetCache().LoadTable(models.TableTitle, []json.RawMessage{raw}); err != nil {
		t.Fatalf("load title: %v", err)
	}
	svc.SetGameDataManager(manager)
	buffs := &awardEffectTestBuffService{}
	titles := &awardEffectTestTitleService{}
	svc.SetBuffService(buffs)
	svc.SetTitleService(titles)
	return &scrollEffectHandler{itemService: svc}, buffs, titles
}

func TestScrollEffectBuffBooks(t *testing.T) {
	h, buffs, _ := newScrollExtraTestHandler(t)
	cases := []struct {
		tid      int
		buffID   int
		duration time.Duration
	}{
		{1141, 762, 3 * time.Hour},
		{2274, 1538, time.Hour},
		{327, BuffNoEncounter, 15 * time.Minute},
		{1857, BuffEncounterOnStill, time.Hour},
		{2056, BuffFullEnemyGroup, time.Hour},
	}
	for _, tc := range cases {
		res, err := h.Apply(context.Background(), nil, &domainchar.Character{ID: 1}, nil, &models.ItemTemplateTemplate{ID: int64(tc.tid), Type: 500, Name: "book"})
		if err != nil {
			t.Fatalf("scroll %d: %v", tc.tid, err)
		}
		last := buffs.requests[len(buffs.requests)-1]
		if !res.ConsumeItem || len(res.GrantedBuffs) != 1 || last.BuffID != tc.buffID || last.Duration != tc.duration {
			t.Fatalf("scroll %d: consume=%v buffs=%d req=%+v", tc.tid, res.ConsumeItem, len(res.GrantedBuffs), last)
		}
	}
}

func TestScrollEffectTeleportBooks(t *testing.T) {
	h := &scrollEffectHandler{}
	for tid, want := range map[int]int{317: 500, 128: 140106, 2137: 140106} {
		res, _ := h.Apply(context.Background(), nil, &domainchar.Character{}, nil, &models.ItemTemplateTemplate{ID: int64(tid), Type: 500})
		if res.TeleportMapID != want || !res.ConsumeItem {
			t.Fatalf("scroll %d: map=%d consume=%v, want %d", tid, res.TeleportMapID, res.ConsumeItem, want)
		}
		if got, ok := ScrollTeleportDestination(tid); !ok || got != want {
			t.Fatalf("ScrollTeleportDestination(%d) = %d, %v", tid, got, ok)
		}
	}
}

func TestScrollEffectMedalGrantsTitle(t *testing.T) {
	h, _, titles := newScrollExtraTestHandler(t)
	res, err := h.Apply(context.Background(), nil, &domainchar.Character{ID: 1}, nil,
		&models.ItemTemplateTemplate{ID: 6474, Type: 500, Name: "Huy Chương Lao Động Gương Mẫu", Description: "Nhận danh hiệu Lao Động Gương Mẫu"})
	if err != nil {
		t.Fatalf("medal: %v", err)
	}
	if titles.grantedID != 77 || !res.ConsumeItem || len(res.GrantedTitles) != 1 {
		t.Fatalf("medal: granted=%d consume=%v titles=%v", titles.grantedID, res.ConsumeItem, res.GrantedTitles)
	}
}

func TestScrollEffectUnsupportedIsKept(t *testing.T) {
	h, buffs, _ := newScrollExtraTestHandler(t)
	for _, tid := range []int{6306, 6372, 41, 3388, 385, 6600, 2514} {
		res, err := h.Apply(context.Background(), nil, &domainchar.Character{ID: 1}, nil, &models.ItemTemplateTemplate{ID: int64(tid), Type: 500, Name: "x"})
		if err != nil {
			t.Fatalf("scroll %d: %v", tid, err)
		}
		if res.ConsumeItem || res.Message == "" || res.TeleportMapID != 0 {
			t.Fatalf("scroll %d: consume=%v msg=%q map=%d", tid, res.ConsumeItem, res.Message, res.TeleportMapID)
		}
	}
	if len(buffs.requests) != 0 {
		t.Fatalf("unexpected buffs: %+v", buffs.requests)
	}
}
