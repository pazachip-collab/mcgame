// Open-sourced by BaoLT

// Type-500 scrolls beyond the expansion books and return scrolls.
//
// Timed buff books add a TBL_BUFF row through the buff service; the RTMP handler pushes it with upLongBuff:
//   - EXP books: 298/368/369 x1.5 (buff 281), 1140/1141 x3 (762), 1142/1143 x5 (764), 2274/2275 pet x3 (1538).
//     The combat service reads buff props 24 (character) and 25 (pet) when it pays battle exp.
//   - Encounter books: 327 no encounters (313), 328/329 constant encounters (314), 1857/1872/1873/2053 encounters
//     while standing still (1203, the client polls cb while it is active), 2055/2056 full enemy groups (1365).
//
// Teleport books set TeleportMapID like the return scrolls: 317 Sách Ragnarok to 500 (Kho Báu Đại Mạc floor 1),
// 128/2137 Sách Dịch Chuyển Mật Đạo to 140106 (Mật Đạo 1). Medals whose text is "Nhận danh hiệu X" grant title X.
// Every other type-500 item (Bí Điển, treasure maps, quest books, exams, summon books, ...) has no server feature
// yet, so it is refused and kept instead of being consumed for nothing.
package item

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	domainbuff "mcgame-server/internal/domain/buff"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

type scrollBuffBook struct {
	BuffID   int
	Duration time.Duration
}

const (
	BuffNoEncounter       = 313
	BuffConstantEncounter = 314
	BuffEncounterOnStill  = 1203
	BuffFullEnemyGroup    = 1365
)

var scrollBuffBooks = map[int]scrollBuffBook{
	298:  {281, time.Hour},
	368:  {281, 3 * time.Hour},
	369:  {281, 12 * time.Hour},
	1140: {762, time.Hour},
	1141: {762, 3 * time.Hour},
	1142: {764, time.Hour},
	1143: {764, 3 * time.Hour},
	2274: {1538, time.Hour},
	2275: {1538, 3 * time.Hour},
	327:  {BuffNoEncounter, 15 * time.Minute},
	328:  {BuffConstantEncounter, 15 * time.Minute},
	329:  {BuffConstantEncounter, time.Hour},
	2053: {BuffEncounterOnStill, 15 * time.Minute},
	1857: {BuffEncounterOnStill, time.Hour},
	1872: {BuffEncounterOnStill, 3 * time.Hour},
	1873: {BuffEncounterOnStill, 6 * time.Hour},
	2055: {BuffFullEnemyGroup, 15 * time.Minute},
	2056: {BuffFullEnemyGroup, time.Hour},
}

var scrollTeleportDestinations = map[int]int{
	317:  500,
	128:  140106,
	2137: 140106,
}

var scrollTitlePattern = regexp.MustCompile(`(?i)nhận danh hiệu\s+(.+)$`)

func ScrollTeleportDestination(templateID int) (int, bool) {
	if mapID, ok := ReturnScrollDestination(templateID); ok {
		return mapID, true
	}
	mapID, ok := scrollTeleportDestinations[templateID]
	return mapID, ok
}

func (h *scrollEffectHandler) applyExtraScroll(ctx context.Context, char *character.Character, tpl *models.ItemTemplateTemplate, result *ItemEffectResult) (*ItemEffectResult, error) {
	templateID := int(tpl.ID)

	if mapID, ok := scrollTeleportDestinations[templateID]; ok {
		result.TeleportMapID = mapID
		return result, nil
	}

	if book, ok := scrollBuffBooks[templateID]; ok {
		return h.applyScrollBuffBook(ctx, char, tpl, book, result)
	}

	if title := scrollTitleName(tpl.Description); title != "" {
		return h.applyScrollTitle(ctx, char, tpl, title, result)
	}

	result.ConsumeItem = false
	result.Message = fmt.Sprintf("%s chưa được hỗ trợ, vật phẩm không bị mất.", tpl.Name)
	return result, nil
}

func (h *scrollEffectHandler) applyScrollBuffBook(ctx context.Context, char *character.Character, tpl *models.ItemTemplateTemplate, book scrollBuffBook, result *ItemEffectResult) (*ItemEffectResult, error) {
	if h.itemService == nil || h.itemService.buffService == nil {
		result.ConsumeItem = false
		result.Message = fmt.Sprintf("%s chưa dùng được lúc này.", tpl.Name)
		return result, nil
	}
	buff, err := h.itemService.buffService.AddOrRefresh(ctx, char.ID, appbuff.AddRequest{
		BuffID:     book.BuffID,
		BuffType:   domainbuff.TypeTimed,
		Source:     "item_scroll",
		Duration:   book.Duration,
		StackCount: 1,
	})
	if err != nil {
		return nil, err
	}
	if buff != nil {
		result.GrantedBuffs = append(result.GrantedBuffs, buff)
	}
	result.Message = fmt.Sprintf("Đã sử dụng %s.", tpl.Name)
	return result, nil
}

func (h *scrollEffectHandler) applyScrollTitle(ctx context.Context, char *character.Character, tpl *models.ItemTemplateTemplate, titleName string, result *ItemEffectResult) (*ItemEffectResult, error) {
	if h.itemService == nil || h.itemService.titleService == nil || h.itemService.gameDataRec == nil {
		result.ConsumeItem = false
		result.Message = fmt.Sprintf("%s chưa dùng được lúc này.", tpl.Name)
		return result, nil
	}
	title := h.itemService.gameDataRec.FindUniqueTitleByName(titleName)
	if title == nil {
		result.ConsumeItem = false
		result.Message = fmt.Sprintf("Chưa có dữ liệu danh hiệu %s, vật phẩm không bị mất.", titleName)
		return result, nil
	}
	grant, err := h.itemService.titleService.GrantTitle(ctx, char.ID, int(title.ID))
	if err != nil {
		return nil, err
	}
	if !grant.Added {
		result.ConsumeItem = false
		result.Message = fmt.Sprintf("Bạn đã có danh hiệu %s.", titleName)
		return result, nil
	}
	result.GrantedTitles = append(result.GrantedTitles, GrantedTitleResult{
		TitleID:       grant.TitleID,
		Titles:        grant.Titles,
		SpecialTitles: grant.SpecialTitles,
		IsSpecial:     grant.IsSpecial,
		Added:         grant.Added,
	})
	result.Message = fmt.Sprintf("Nhận được danh hiệu %s.", titleName)
	return result, nil
}

func scrollTitleName(description string) string {
	m := scrollTitlePattern.FindStringSubmatch(strings.TrimSpace(strings.ReplaceAll(description, `\n`, " ")))
	if len(m) < 2 {
		return ""
	}
	return strings.Trim(strings.TrimSpace(m[1]), ".!\"“”")
}
