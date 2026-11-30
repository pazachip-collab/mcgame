// Open-sourced by BaoLT

// Short pet names in bag descriptions. Some bags name the pet by the start of
// its template name only ("Chứa pet Đại Thánh" for "Đại Thánh Chí Tôn"). When
// the exact alias match finds nothing, the words after "pet" (up to a stop
// word such as "phẩm chất") are matched as a prefix of the base creature
// names; the match is used only when exactly one base creature fits.
package item

import (
	"regexp"
	"strconv"
	"strings"

	"mcgame-server/internal/gamedata/models"
)

var petPrefixPhrasePattern = regexp.MustCompile(`(?:(\d+) )?\bpet `)

var petPrefixStopWords = map[string]bool{
	"pham": true, "chat": true, "cap": true, "va": true, "mau": true,
	"bao": true, "xac": true, "he": true, "so": true, "trong": true,
}

func collectPetPrefixCandidates(text string, creatures []*models.CreatureTemplate) []petSummonCandidate {
	result := make([]petSummonCandidate, 0)
	for _, match := range petPrefixPhraseMatches(text) {
		templateID, ok := uniqueCreatureByPrefix(match.phrase, creatures)
		if !ok {
			continue
		}
		result = append(result, petSummonCandidate{
			TemplateID: templateID,
			Count:      match.count,
			Start:      match.start,
			End:        match.start + len(match.phrase),
			Alias:      match.phrase,
			MatchKind:  match.kind,
			Groups:     1,
		})
	}
	return result
}

type petPrefixPhrase struct {
	phrase string
	count  int
	kind   int
	start  int
}

func petPrefixPhraseMatches(text string) []petPrefixPhrase {
	result := make([]petPrefixPhrase, 0)
	for _, loc := range petPrefixPhrasePattern.FindAllStringSubmatchIndex(text, -1) {
		count, kind := 1, 1
		if loc[2] >= 0 {
			if n, err := strconv.Atoi(text[loc[2]:loc[3]]); err == nil && n > 0 {
				count, kind = n, 2
			}
		}
		words := make([]string, 0)
		for _, word := range strings.Fields(text[loc[1]:]) {
			if petPrefixStopWords[word] || isAllDigits(word) || word == "pet" {
				break
			}
			words = append(words, word)
		}
		if len(words) == 0 {
			continue
		}
		result = append(result, petPrefixPhrase{phrase: strings.Join(words, " "), count: count, kind: kind, start: loc[0]})
	}
	return result
}

func uniqueCreatureByPrefix(phrase string, creatures []*models.CreatureTemplate) (int, bool) {
	matched := 0
	for _, creature := range creatures {
		if creature == nil || creature.ID <= 0 {
			continue
		}
		name := strings.TrimSpace(normalizePetSummonText(creature.Name))
		if name == "" || strings.ContainsAny(creature.Name, "【[(（") {
			continue
		}
		if name != phrase && !strings.HasPrefix(name, phrase+" ") {
			continue
		}
		if matched != 0 {
			return 0, false
		}
		matched = int(creature.ID)
	}
	return matched, matched != 0
}

func isAllDigits(word string) bool {
	for _, r := range word {
		if r < '0' || r > '9' {
			return false
		}
	}
	return word != ""
}
