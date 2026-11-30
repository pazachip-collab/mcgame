// Open-sourced by BaoLT

// Tests that a won Beast Handbook battle records the daily win for each player character.
package combat

import (
	"context"
	"testing"

	domaincombat "mcgame-server/internal/domain/combat"

	"go.uber.org/zap/zaptest"
)

type recordedBossDailyWin struct {
	characterID int64
	bossID      int
}

type fakeBossDailyWinRecorder struct {
	wins []recordedBossDailyWin
}

func (f *fakeBossDailyWinRecorder) RecordBossDailyWin(_ context.Context, characterID int64, dailyBossID int) error {
	f.wins = append(f.wins, recordedBossDailyWin{characterID: characterID, bossID: dailyBossID})
	return nil
}

func newBossDailyTestBattle(dailyBossID int) *domaincombat.Battle {
	battle := domaincombat.NewBattle(domaincombat.BattleTypePVE, 0)
	player := domaincombat.NewParticipant("1", "player", domaincombat.SidePlayer, false)
	player.EntityType = domaincombat.ParticipantTypeCharacter
	player.EntityID = 1
	player.CurrentHP = 50
	battle.AddParticipant(player)
	enemy := domaincombat.NewParticipant("npc_1", "boss", domaincombat.SideEnemy, true)
	enemy.EntityType = domaincombat.ParticipantTypeCreature
	enemy.EntityID = 1893
	enemy.IsAlive = false
	battle.AddParticipant(enemy)
	battle.Start()
	if dailyBossID > 0 {
		battle.BossCtx = &domaincombat.BossContext{Source: "daily", DailyBossID: dailyBossID}
	}
	return battle
}

func TestEndBattle_RecordsBossDailyWinOnPlayerVictory(t *testing.T) {
	recorder := &fakeBossDailyWinRecorder{}
	service := NewService(newTestBattleRepo(), &testBattleLogRepo{}, nil, &testCharacterRepo{}, nil, nil, zaptest.NewLogger(t))
	service.SetBossDailyWinRecorder(recorder)

	service.EndBattle(context.Background(), newBossDailyTestBattle(2204), domaincombat.SidePlayer)

	if len(recorder.wins) != 1 || recorder.wins[0] != (recordedBossDailyWin{characterID: 1, bossID: 2204}) {
		t.Fatalf("recorded wins = %#v, want one win for char 1 boss 2204", recorder.wins)
	}
}

func TestEndBattle_DoesNotRecordBossDailyWinOnLossOrNonDaily(t *testing.T) {
	recorder := &fakeBossDailyWinRecorder{}
	service := NewService(newTestBattleRepo(), &testBattleLogRepo{}, nil, &testCharacterRepo{}, nil, nil, zaptest.NewLogger(t))
	service.SetBossDailyWinRecorder(recorder)

	service.EndBattle(context.Background(), newBossDailyTestBattle(2204), domaincombat.SideEnemy)
	service.EndBattle(context.Background(), newBossDailyTestBattle(0), domaincombat.SidePlayer)

	if len(recorder.wins) != 0 {
		t.Fatalf("recorded wins = %#v, want none", recorder.wins)
	}
}
