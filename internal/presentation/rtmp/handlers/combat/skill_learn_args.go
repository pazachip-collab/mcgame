// Open-sourced by BaoLT

// Argument parsing for skillLearnByClient. The Flash client sends the skill id
// from its TBL_SKILL data row and the slot from SkillSlotVO.position, which is
// typed String, so both may arrive as AMF0 strings ("1841", "3") as well as
// numbers. An empty or non-positive position clears the slot.

package combat

import (
	"strconv"
	"strings"

	pkgerrors "mcgame-server/pkg/errors"
)

func parseSkillLearnInt(value interface{}) (int, bool) {
	switch v := value.(type) {
	case float64:
		return int(v), true
	case int:
		return v, true
	case int64:
		return int(v), true
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return 0, false
		}
		if n, err := strconv.Atoi(trimmed); err == nil {
			return n, true
		}
		if f, err := strconv.ParseFloat(trimmed, 64); err == nil {
			return int(f), true
		}
		return 0, false
	default:
		return 0, false
	}
}

func parseSkillLearnPosition(args []interface{}) (*int, bool, error) {
	if len(args) < 2 {
		return nil, false, nil
	}
	if args[1] == nil {
		return nil, true, nil
	}
	if s, ok := args[1].(string); ok && strings.TrimSpace(s) == "" {
		return nil, true, nil
	}

	position, ok := parseSkillLearnInt(args[1])
	if !ok {
		return nil, false, pkgerrors.ErrInvalidArgs
	}
	if position <= 0 {
		return nil, true, nil
	}
	return &position, true, nil
}
