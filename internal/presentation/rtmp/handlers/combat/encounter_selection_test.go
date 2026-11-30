package combat

import (
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func encounterTestEntries() []*models.MapCreatureTemplate {
	return []*models.MapCreatureTemplate{
		{Cid: 1, StartRate: 0, EndRate: 50},
		{Cid: 2, StartRate: 50, EndRate: 99},
		{Cid: 3, BossFlag: 2, StartRate: 99.5, EndRate: 100},
	}
}

func fixedRolls(values ...float64) func() float64 {
	i := 0
	return func() float64 {
		v := values[i%len(values)]
		i++
		return v
	}
}

func TestSelectMapCreaturesIncludesRareRow(t *testing.T) {
	got := selectMapCreaturesWithRoll(encounterTestEntries(), 2, fixedRolls(99.7, 10), func(int) int { return 0 })
	if len(got) != 2 || got[0].Cid != 3 || got[1].Cid != 1 {
		t.Fatalf("unexpected selection: %+v", got)
	}
}

func TestSelectMapCreaturesAllowsOnlyOneRarePerBattle(t *testing.T) {
	got := selectMapCreaturesWithRoll(encounterTestEntries(), 3, fixedRolls(99.7), func(int) int { return 1 })
	if got[0].Cid != 3 || got[1].Cid != 2 || got[2].Cid != 2 {
		t.Fatalf("unexpected selection: %v %v %v", got[0].Cid, got[1].Cid, got[2].Cid)
	}
}

func TestSelectMapCreaturesGapFallsBackToNormal(t *testing.T) {
	got := selectMapCreaturesWithRoll(encounterTestEntries(), 1, fixedRolls(99.2), func(n int) int { return n - 1 })
	if got[0].BossFlag != 0 {
		t.Fatalf("gap roll picked a rare creature: %+v", got[0])
	}
}

func TestSelectMapCreaturesBossOnlyMapReturnsNothing(t *testing.T) {
	entries := []*models.MapCreatureTemplate{{Cid: 9, BossFlag: 1, StartRate: 0, EndRate: 100}}
	if hasNormalMapCreature(entries) {
		t.Fatal("boss-only map reported normal creatures")
	}
	if got := selectMapCreaturesWithRoll(entries, 2, fixedRolls(10), func(int) int { return 0 }); got != nil {
		t.Fatalf("expected nil, got %+v", got)
	}
}

func TestClampEnemyCountToMap(t *testing.T) {
	m := &models.MapTemplate{BasicMinNum: 2, BasicMaxNum: 3}
	if got := clampEnemyCountToMap(1, m); got != 2 {
		t.Fatalf("min clamp = %d", got)
	}
	if got := clampEnemyCountToMap(5, m); got != 3 {
		t.Fatalf("max clamp = %d", got)
	}
	if got := clampEnemyCountToMap(4, &models.MapTemplate{}); got != 4 {
		t.Fatalf("zero bounds should not clamp, got %d", got)
	}
	if got := clampEnemyCountToMap(4, nil); got != 4 {
		t.Fatalf("nil map should not clamp, got %d", got)
	}
}
