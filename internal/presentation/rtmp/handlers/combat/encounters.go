// Open-sourced by BaoLT

// Random encounter detection and creature selection for map movement.
// cbom (posX, posY) rolls an encounter while walking; cb (no args) is polled by the client every ~2.2 s while buff
// 1203 (Gặp Địch Tại Chỗ) is active and always rolls a fight. Encounter buffs: 313 Không Gặp Địch suppresses every
// encounter, 314 Gặp Địch (Sách Gặp Địch Điên Cuồng) makes every roll succeed, 1365 Mãn Quái uses the largest enemy
// group for the party size. The random-encounter cooldown still applies to all of them.
package combat

import (
	"context"
	"math/rand"
	"strconv"

	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	defaultRandomEncounterRate = 0.3
	maxRandomEncounterRate     = 0.75
)

func (h *Handler) CheckBattleOnMove(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	var posX, posY int
	switch v := args[0].(type) {
	case float64:
		posX = int(v)
	case int:
		posX = v
	default:
		return nil, pkgerrors.ErrInvalidArgs
	}

	switch v := args[1].(type) {
	case float64:
		posY = int(v)
	case int:
		posY = v
	default:
		return nil, pkgerrors.ErrInvalidArgs
	}

	return h.checkRandomEncounter(ctx, posX, posY, false)
}

func (h *Handler) CheckBattleStill(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.checkRandomEncounter(ctx, -1, -1, true)
}

func (h *Handler) checkRandomEncounter(ctx *rtmp.RPCContext, posX, posY int, still bool) (interface{}, error) {
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return nil, err
	}

	existingBattle, _ := h.combatService.GetPlayerBattle(characterID)
	if existingBattle != nil && existingBattle.IsActive() {
		if shouldResolveDefeatedPlayerBattle(existingBattle, characterID) {
			h.combatService.EndBattle(ctx.Context, existingBattle, combatdomain.SideEnemy)
			if h.battleService != nil {
				h.battleService.ClearBattleDeadlines(existingBattle.ID)
			}
			ctx.Connection.ClearBattle()
		} else {
			return map[string]interface{}{
				"success":  true,
				"inBattle": true,
			}, nil
		}
	}

	currentMapID, _ := ctx.Connection.GetSceneInfo()
	if currentMapID == 0 {
		currentMapID = char.MapID
	}

	isSafeMap := false
	if h.gameData != nil {
		mapTemplate := h.gameData.GetMap(currentMapID)
		if mapTemplate != nil {
			isSafeMap = mapTemplate.SafeFlag > 0
		}
	}

	buffs := h.activeEncounterBuffs(ctx, characterID)
	if isSafeMap || buffs[appitem.BuffNoEncounter] || (still && !buffs[appitem.BuffEncounterOnStill]) {
		return map[string]interface{}{
			"success":     true,
			"inBattle":    false,
			"encountered": false,
		}, nil
	}

	if ctx.Connection.IsRandomEncounterOnCooldown(ctx.Timestamp) {
		return map[string]interface{}{
			"success":     true,
			"inBattle":    false,
			"encountered": false,
		}, nil
	}

	encounterRate := defaultRandomEncounterRate
	if h.gameData != nil {
		mapTemplate := h.gameData.GetMap(currentMapID)
		if mapTemplate != nil {
			encounterRate = normalizeEncounterRate(mapTemplate.BasicBattleRate)
		}
	}
	if encounterRate > 0 && (still || buffs[appitem.BuffConstantEncounter]) {
		encounterRate = 1
	}
	if encounterRate <= 0 {
		return map[string]interface{}{
			"success":     true,
			"inBattle":    false,
			"encountered": false,
		}, nil
	}

	roll := rand.Float64()

	h.logger.Debug("CheckBattleOnMove",
		zap.Int64("character_id", characterID),
		zap.Int("map_id", currentMapID),
		zap.Int("pos_x", posX),
		zap.Int("pos_y", posY),
		zap.Float64("encounter_rate", encounterRate),
		zap.Float64("roll", roll))

	if roll < encounterRate && h.gameData != nil {
		mapCreatures := h.gameData.GetMapCreaturesByMapID(currentMapID)
		if hasNormalMapCreature(mapCreatures) {
			battleRoster := h.eligibleBattleRoster(ctx.Context, characterID, currentMapID)
			playerCount := len(battleRoster)
			if playerCount <= 0 {
				playerCount = 1
			}
			rawEnemyCount := h.getEnemyCountForPlayers(playerCount)
			if buffs[appitem.BuffFullEnemyGroup] {
				rawEnemyCount = maxEnemyCountForPlayers(playerCount)
			}
			enemyCount := clampEnemyCountToMap(rawEnemyCount, h.gameData.GetMap(currentMapID))

			selectedMapCreatures := h.selectRandomMapCreatures(mapCreatures, enemyCount)
			mapLevel := 0
			if mt := h.gameData.GetMap(currentMapID); mt != nil {
				mapLevel = int(mt.Level)
				if mapLevel <= 0 {
					mapLevel = int(mt.Lv)
				}
			}
			creatureTemplates := make([]appcombat.NPCTemplateData, 0, len(selectedMapCreatures))
			for _, mc := range selectedMapCreatures {
				creature := h.gameData.GetCreature(int(mc.Cid))
				if creature == nil {
					continue
				}
				level := int(mc.Level)
				if level <= 0 {
					level = int(creature.UseLv)
				}
				if level <= 0 && mapLevel > 0 {
					level = mapLevel
				}
				if level <= 0 {
					level = 10
				}
				template := appcombat.CalculateCreatureStats(creature, level)
				template = appcombat.NormalizeEncounterTemplateForPlayer(template, char.Level)
				template.Exp = int(mc.Exp)
				template.ExpMulti = mc.ExpMulti
				template.BossFlag = int(mc.BossFlag)
				template.WithCloud = int(mc.WithCloud)
				creatureTemplates = append(creatureTemplates, template)
			}

			if len(creatureTemplates) == 0 {
				h.logger.Warn("No valid creatures found for map", zap.Int("map_id", currentMapID))
				return map[string]interface{}{
					"success":     true,
					"inBattle":    false,
					"encountered": false,
				}, nil
			}

			h.logger.Info("Random encounter triggered",
				zap.Int64("character_id", characterID),
				zap.Int("map_id", currentMapID),
				zap.Int("player_count", playerCount),
				zap.Int("enemy_count", len(creatureTemplates)))

			playerInFront := ctx.Connection == nil || ctx.Connection.IsPlayerInFront()

			channelID := 0
			if ctx.Connection != nil {
				channelID = ctx.Connection.GetChannelID()
			}
			battle, err := h.combatService.StartPVEBattleWithRoster(ctx.Context, battleRoster, currentMapID, channelID, creatureTemplates, playerInFront)
			if err != nil {
				h.logger.Warn("Failed to start random encounter battle",
					zap.Int64("character_id", characterID),
					zap.Bool("player_in_front", playerInFront),
					zap.Error(err))
				return map[string]interface{}{
					"success":     true,
					"inBattle":    false,
					"encountered": false,
				}, nil
			}

			h.setRandomEncounterCooldownForParticipants(battle, ctx.Timestamp.Add(randomEncounterCooldown))

			firstNPCID := 0
			if len(creatureTemplates) > 0 {
				firstNPCID = creatureTemplates[0].ID
			}

			battleData := h.notifyBattleStarted(battle)

			h.logger.Info("Sending onBattleStart",
				zap.String("battle_field_id", battle.BattleFieldID),
				zap.Bool("player_in_front", playerInFront),
				zap.Any("onBattleStartData", battleData))

			return map[string]interface{}{
				"success":     true,
				"inBattle":    true,
				"encountered": true,
				"battleId":    battle.ID,
				"npcId":       firstNPCID,
			}, nil
		}
	}

	return map[string]interface{}{
		"success":     true,
		"inBattle":    false,
		"encountered": false,
	}, nil
}

func normalizeEncounterRate(raw float64) float64 {
	if raw <= 0 {
		return 0
	}
	if raw > 1 {
		raw = raw / 1000.0
	}
	if raw < defaultRandomEncounterRate {
		return defaultRandomEncounterRate
	}
	if raw > maxRandomEncounterRate {
		return maxRandomEncounterRate
	}
	return raw
}

type EncounterBuffReader interface {
	ActiveBuffIDs(ctx context.Context, characterID int64) map[int]bool
}

func (h *Handler) SetEncounterBuffReader(reader EncounterBuffReader) {
	h.encounterBuffs = reader
}

func (h *Handler) activeEncounterBuffs(ctx *rtmp.RPCContext, characterID int64) map[int]bool {
	if h.encounterBuffs == nil {
		return map[int]bool{}
	}
	return h.encounterBuffs.ActiveBuffIDs(ctx.Context, characterID)
}

func maxEnemyCountForPlayers(playerCount int) int {
	switch playerCount {
	case 2:
		return 4
	case 3, 4, 5:
		return 5
	default:
		return 2
	}
}

func (h *Handler) getEnemyCountForPlayers(playerCount int) int {
	var minEnemies int
	var maxEnemies int
	switch playerCount {
	case 1:
		minEnemies, maxEnemies = 1, 2
	case 2:
		minEnemies, maxEnemies = 2, 4
	case 3:
		minEnemies, maxEnemies = 3, 5
	case 4, 5:
		minEnemies, maxEnemies = 4, 5
	default:
		minEnemies, maxEnemies = 1, 2
	}
	return minEnemies + rand.Intn(maxEnemies-minEnemies+1)
}
