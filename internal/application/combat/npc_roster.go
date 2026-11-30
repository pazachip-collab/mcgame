// Open-sourced by BaoLT

// NPC battle rosters: hitNpc / clickBoss build the enemy side from data_tbl_npc_creature (all rows of the NPC's nid,
// e.g. a world boss plus its 9 minions, at the levels the table gives), the same way the boss handbook battle does.
// NPCs with no npc_creature rows fall back to the legacy single-template path. When the NPC is a schedule (world) boss,
// the battle carries BossCtx{Source: schedule, BossNID: nid} so the kill hook and boss loot key off the NPC id instead
// of enemy creature ids (a creature whose id equals some boss nid no longer counts as that boss).
package combat

import (
	"context"
	"fmt"

	"mcgame-server/internal/domain/combat"
	domainbossloot "mcgame-server/internal/domain/bossloot"
)

func (s *Service) BuildNPCRosterTemplates(npcID int) []NPCTemplateData {
	gm := s.getGameDataManager()
	if gm == nil {
		return nil
	}
	rows := gm.GetNpcCreaturesByNid(npcID)
	templates := make([]NPCTemplateData, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		cid := int(row.Cid)
		creature := gm.GetCreature(cid)
		if creature == nil {
			continue
		}
		level := int(row.Level)
		if level <= 0 {
			level = int(creature.UseLv)
		}
		if level <= 0 {
			level = 10
		}
		tpl := CalculateCreatureStats(creature, level)
		tpl.ID = cid
		tpl.Exp = int(row.Exp)
		tpl.ExpMulti = row.ExpMulti
		tpl.BossFlag = int(row.BossFlag)
		if tpl.Name == "" {
			tpl.Name = fmt.Sprintf("NPC #%d", cid)
		}
		templates = append(templates, tpl)
	}
	return templates
}

func (s *Service) StartNPCBattle(ctx context.Context, roster []int64, mapID, channelID, npcID int, playerInFront bool) (*combat.Battle, error) {
	templates := s.BuildNPCRosterTemplates(npcID)
	if len(templates) == 0 {
		if len(roster) == 0 {
			return nil, fmt.Errorf("start npc battle: empty roster")
		}
		tpl, err := s.BuildNPCTemplateForCharacter(ctx, roster[0], npcID)
		if err != nil {
			return nil, err
		}
		templates = []NPCTemplateData{tpl}
	}

	battle, err := s.StartPVEBattleWithRoster(ctx, roster, mapID, channelID, templates, playerInFront)
	if err != nil {
		return nil, err
	}
	if bossCtx := s.scheduleBossContext(npcID); bossCtx != nil {
		battle.BossCtx = bossCtx
	}
	return battle, nil
}

func (s *Service) scheduleBossContext(npcID int) *combat.BossContext {
	if s.scheduleBoss == nil {
		return nil
	}
	cfg, ok := s.scheduleBoss.LookupConfig(npcID)
	if !ok || cfg == nil {
		return nil
	}
	return &combat.BossContext{
		BossNID: npcID,
		Source:  string(domainbossloot.SourceSchedule),
		Tier:    string(cfg.Tier),
	}
}
