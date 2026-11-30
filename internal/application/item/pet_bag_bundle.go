// Open-sourced by BaoLT

// Pet bag extras read from the bag description when data_tbl_item_award has
// no rows for it: the pet quality ("phẩm chất 1.5"), items bundled with the
// pets ("và 1 Nội Đơn Tinh Linh"), and items that only drop by chance
// ("Xác suất nhận 1 Quả Đào Ngàn Năm", rolled at petBagChancePercent).
package item

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

const petBagChancePercent = 20

type petBagBundledItem struct {
	TemplateID int
	Count      int
	Chance     bool
}

type itemNameFinder interface {
	FindItemByName(name string) *models.ItemTemplateTemplate
}

var (
	petBagQualityPattern    = regexp.MustCompile(`(?i)phẩm chất\s*(\d+(?:[.,]\d+)?)`)
	petBagChanceSplit       = regexp.MustCompile(`(?i)(?:có\s+)?xác suất nhận`)
	petBagPieceSplit        = regexp.MustCompile(`[,、，;；。]|\s+và\s+`)
	petBagLeadingCount      = regexp.MustCompile(`^(\d+)\s+(.+)$`)
	petBagTrailingCount     = regexp.MustCompile(`^(.+?)\s*[*x×]\s*(\d+)$`)
	petBagParenthesisNote   = regexp.MustCompile(`\([^)]*\)`)
	petBagPetMentionPattern = regexp.MustCompile(`(?i)(^|\s)pet(\s|$)|phẩm chất|bảo bảo`)
)

func petBagQuality(description string) float64 {
	m := petBagQualityPattern.FindStringSubmatch(description)
	if len(m) < 2 {
		return 0
	}
	q, err := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
	if err != nil || q <= 0 || q > 25 {
		return 0
	}
	return q
}

func cleanPetBagDescription(description string) string {
	text := strings.ReplaceAll(description, `\n`, " ")
	text = strings.ReplaceAll(text, "（", "(")
	text = strings.ReplaceAll(text, "）", ")")
	text = petBagParenthesisNote.ReplaceAllString(text, " ")
	return strings.Join(strings.Fields(text), " ")
}

func parsePetBagBundledItems(description string, finder itemNameFinder) []petBagBundledItem {
	if finder == nil {
		return nil
	}
	text := cleanPetBagDescription(description)
	sections := []string{text}
	if loc := petBagChanceSplit.FindStringIndex(text); loc != nil {
		sections = []string{text[:loc[0]], text[loc[1]:]}
	}

	result := make([]petBagBundledItem, 0)
	for idx, section := range sections {
		for _, piece := range petBagPieceSplit.Split(section, -1) {
			piece = strings.Trim(strings.TrimSpace(piece), ".!\"“”")
			if piece == "" || petBagPetMentionPattern.MatchString(piece) {
				continue
			}
			name, count := piece, 1
			if m := petBagLeadingCount.FindStringSubmatch(piece); m != nil {
				count, _ = strconv.Atoi(m[1])
				name = m[2]
			} else if m := petBagTrailingCount.FindStringSubmatch(piece); m != nil {
				name = m[1]
				count, _ = strconv.Atoi(m[2])
			}
			if count <= 0 {
				continue
			}
			tpl := finder.FindItemByName(name)
			if tpl == nil {
				continue
			}
			result = append(result, petBagBundledItem{TemplateID: int(tpl.ID), Count: count, Chance: idx == 1})
		}
	}
	return result
}

func (s *Service) rollPetBagBundle(items []petBagBundledItem) []petBagBundledItem {
	kept := make([]petBagBundledItem, 0, len(items))
	for _, it := range items {
		if it.Chance && s.randomIntInclusive(1, 100) > petBagChancePercent {
			continue
		}
		kept = append(kept, it)
	}
	return kept
}

func (s *Service) ensurePetBagBundleCapacity(ctx context.Context, charID int64, items []petBagBundledItem) error {
	specs := make([]bagRewardSpec, 0, len(items))
	for _, it := range items {
		specs = append(specs, bagRewardSpec{TemplateID: it.TemplateID, ItemType: domainitem.ItemTypeConsumable, Count: it.Count})
	}
	return s.ensureBagCapacityForRewards(ctx, charID, specs)
}

func (s *Service) grantPetBagBundle(ctx context.Context, charID int64, items []petBagBundledItem) ([]*GrantedItemResult, error) {
	granted := make([]*GrantedItemResult, 0, len(items))
	for _, it := range items {
		added, err := s.AddItem(ctx, charID, it.TemplateID, domainitem.ItemTypeConsumable, it.Count)
		if err != nil {
			return granted, err
		}
		granted = append(granted, &GrantedItemResult{TemplateID: it.TemplateID, Count: it.Count, Item: added})
	}
	return granted, nil
}

func (s *Service) contractPetBagPets(ctx context.Context, charID int64, templateIDs []int, quality float64) ([]*domainpet.Pet, error) {
	if quality > 0 {
		if awardPetService, ok := s.petService.(petAwardQualityContractService); ok {
			return awardPetService.ContractPetsWithAwardQuality(ctx, charID, templateIDs, quality)
		}
		if scaled := int(quality*10 + 0.5); scaled > 0 {
			return s.petService.ContractPetsWithQuality(ctx, charID, templateIDs, scaled)
		}
	}
	return s.petService.ContractPets(ctx, charID, templateIDs)
}
