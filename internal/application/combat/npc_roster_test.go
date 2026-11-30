package combat

import (
	"context"
	"encoding/json"
	"testing"

	appsb "mcgame-server/internal/application/scheduleboss"
	domaincharacter "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainsb "mcgame-server/internal/domain/scheduleboss"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"
)

func makeNPCRosterGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	gm := gamedata.NewManager(nil, zap.NewNop())
	creatures := []json.RawMessage{
		json.RawMessage(`{"id":127,"name":"Boss","use_lv":1}`),
		json.RawMessage(`{"id":137,"name":"Minion","use_lv":1}`),
	}
	if err := gm.GetCache().LoadTable(models.TableCreature, creatures); err != nil {
		t.Fatalf("LoadTable(TBL_CREATURE) error = %v", err)
	}
	rows := []json.RawMessage{
		json.RawMessage(`{"id":1,"nid":169,"cid":127,"level":95,"boss_flag":1,"exp":800000}`),
		json.RawMessage(`{"id":2,"nid":169,"cid":137,"level":95,"boss_flag":0,"exp":-1}`),
		json.RawMessage(`{"id":3,"nid":169,"cid":137,"level":95,"boss_flag":0,"exp":-1}`),
	}
	if err := gm.GetCache().LoadTable(models.TableNpcCreature, rows); err != nil {
		t.Fatalf("LoadTable(TBL_NPC_CREATURE) error = %v", err)
	}
	return gm
}

func TestBuildNPCRosterTemplatesUsesNpcCreatureRows(t *testing.T) {
	service := NewService(newTestBattleRepo(), nil, nil, &testCharacterRepo{}, nil, &testPetRepo{}, zaptest.NewLogger(t))
	service.SetGameDataManager(makeNPCRosterGameData(t))

	got := service.BuildNPCRosterTemplates(169)
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	if got[0].ID != 127 || got[0].Level != 95 || got[0].BossFlag != 1 || got[0].Exp != 800000 {
		t.Fatalf("boss template = %+v", got[0])
	}
	if got[1].ID != 137 || got[1].Level != 95 || got[1].BossFlag != 0 {
		t.Fatalf("minion template = %+v", got[1])
	}
	if rows := service.BuildNPCRosterTemplates(999); len(rows) != 0 {
		t.Fatalf("unknown nid returned %d templates", len(rows))
	}
}

func TestStartNPCBattleTagsScheduleBoss(t *testing.T) {
	charRepo := &testCharacterRepo{character: &domaincharacter.Character{ID: 1, Name: "tester", ClassID: 1, Level: 100}}
	service := NewService(newTestBattleRepo(), nil, nil, charRepo, nil, &testPetRepo{}, zaptest.NewLogger(t))
	service.SetGameDataManager(makeNPCRosterGameData(t))
	cache := appsb.NewConfigCache([]domainsb.BossConfig{{NID: 169, MapID: 19, Level: 95, Tier: domainsb.TierNormal, IsActive: true}})
	service.SetScheduleBossService(appsb.New(nil, cache, nil, nil, zap.NewNop()))

	battle, err := service.StartNPCBattle(context.Background(), []int64{1}, 19, 1, 169, true)
	if err != nil {
		t.Fatalf("StartNPCBattle() error = %v", err)
	}
	enemies := battle.GetParticipantsBySide(domaincombat.SideEnemy)
	if len(enemies) != 3 {
		t.Fatalf("enemy count = %d, want 3", len(enemies))
	}
	if battle.BossCtx == nil || battle.BossCtx.BossNID != 169 || battle.BossCtx.Source != "schedule" {
		t.Fatalf("BossCtx = %+v", battle.BossCtx)
	}
}

func TestDetectBossKillsIgnoresCreatureIDMatchingBossNID(t *testing.T) {
	service := NewService(newTestBattleRepo(), nil, nil, &testCharacterRepo{}, nil, &testPetRepo{}, zaptest.NewLogger(t))
	cache := appsb.NewConfigCache([]domainsb.BossConfig{{NID: 169, Tier: domainsb.TierNormal, IsActive: true}})
	service.SetScheduleBossService(appsb.New(nil, cache, nil, nil, zap.NewNop()))

	battle := domaincombat.NewBattle(domaincombat.BattleTypePVE, 19)
	battle.AddParticipant(&domaincombat.Participant{ID: "e1", Side: domaincombat.SideEnemy, EntityType: domaincombat.ParticipantTypeCreature, EntityID: 169})
	if kills := service.detectBossKills(battle); len(kills) != 0 {
		t.Fatalf("plain creature 169 counted as boss kill: %+v", kills)
	}

	battle.BossCtx = &domaincombat.BossContext{BossNID: 169, Source: "schedule", Tier: "normal"}
	if kills := service.detectBossKills(battle); len(kills) != 1 || kills[0].BossNID != 169 {
		t.Fatalf("kills = %+v", kills)
	}
}
