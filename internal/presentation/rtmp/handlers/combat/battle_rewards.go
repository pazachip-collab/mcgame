// Open-sourced by BaoLT

// Post-battle progress callbacks: persist the player's HP/MP/SP, then send EXP/level,
// pet progress, reward items, caught pets and the bag-capacity warning to the client.
// battlePlayEnd uses it after a played battle; DeliverBattleRewards lets other handlers
// (the Beast Handbook quick battle) reuse it for a battle resolved without playback.
package combat

import (
	"fmt"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) DeliverBattleRewards(ctx *rtmp.RPCContext, battle *combatdomain.Battle) {
	if ctx == nil || ctx.Connection == nil || battle == nil || battle.Result == nil {
		return
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return
	}
	h.sendBattleProgressCallbacks(ctx, characterID, battle, battle.Result, battle.Result.ToDTOForCharacter(characterID))
}

func (h *Handler) sendBattleProgressCallbacks(ctx *rtmp.RPCContext, characterID int64, battle *combatdomain.Battle, result *combatdomain.BattleResult, rewardDTO map[string]interface{}) {
	playerParticipant := battle.GetParticipant(fmt.Sprintf("%d", characterID))
	if playerParticipant != nil {
		char, charErr := h.charService.GetByID(ctx.Context, characterID)
		if charErr == nil {
			char.CurrentHP = playerParticipant.CurrentHP
			char.CurrentMP = playerParticipant.CurrentMP
			char.CurrentSP = playerParticipant.CurrentSP
			if err := h.charService.Save(ctx.Context, char); err != nil {
				h.logger.Warn("Failed to save character HP after battle", zap.Error(err))
			} else {
				rewardSnapshot := result.CharacterReward(characterID)
				expReward := int64(0)
				leveledUp := false
				skills := []map[string]interface{}{}
				if rewardSnapshot != nil {
					expReward = rewardSnapshot.ExpReward
					leveledUp = rewardSnapshot.LeveledUp
				}
				if leveledUp && h.skillService != nil {
					loadedSkills, skillErr := h.skillService.GetSkillsForCallback(ctx.Context, characterID)
					if skillErr != nil {
						h.logger.Warn("Failed to build skill callback payload after battle level up",
							zap.Int64("character_id", characterID),
							zap.Error(skillErr))
					} else {
						skills = loadedSkills
					}
				}
				var bonusesPtr *domainchar.EquipmentStatBonuses
				if h.itemService != nil {
					bonuses := h.itemService.AggregateEquipmentStats(ctx.Context, characterID)
					bonusesPtr = &bonuses
				}
				sendBattleCharacterProgressCallbacks(ctx.Connection, char, expReward, leveledUp, bonusesPtr, skills)
				battlePet, hasBattlePet := playerBattlePetParticipantByOwner(battle.Participants, ctx.CharacterID)
				if hasBattlePet && h.petService != nil {
					refreshedPet, petErr := h.petService.GetPetDetail(ctx.Context, characterID, battlePet.EntityID)
					if petErr != nil {
						h.logger.Warn("Failed to load battle pet for progress refresh",
							zap.Int64("character_id", characterID),
							zap.Error(petErr))
					} else if refreshedPet != nil {
						sendBattlePetProgressCallbacks(ctx.Connection, refreshedPet, refreshedPet.Level > battlePet.Level)
					}
				}
				sendBattleRewardItemCallbacks(ctx.Connection, rewardDTO, h.gameData)
				if pets, ok := rewardDTO["pets"].([]map[string]interface{}); ok {
					for _, petReward := range pets {
						if petData, ok := petReward["pet"].(map[string]interface{}); ok {
							_ = ctx.Connection.SendCallback("onAddPet", petData)
						}
					}
				}
				if h.itemService != nil {
					rtmputils.CheckBagCapacityWarning(ctx.Context, ctx.Connection, h.itemService, characterID)
				}
			}
		}
	}
}
