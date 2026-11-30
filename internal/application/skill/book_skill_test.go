// Open-sourced by BaoLT

package skill

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func TestCombatSkillNameFromBook(t *testing.T) {
	cases := map[string]string{
		"Sách Kỹ Năng - Viêm Bạo":      "Viêm Bạo",
		"Sách Kỹ Năng- Cường Thể":      "Cường Thể",
		"Sách Kỹ Năng - Nộ Lôi Chiến ": "Nộ Lôi Chiến",
	}
	for in, want := range cases {
		got, ok := CombatSkillNameFromBook(in)
		if !ok || got != want {
			t.Fatalf("CombatSkillNameFromBook(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"Sách Kỹ Năng Tình Nhân - Đồng Khí Liên Chi", "Bình Máu", "Sách Kỹ Năng - "} {
		if _, ok := CombatSkillNameFromBook(in); ok {
			t.Fatalf("CombatSkillNameFromBook(%q) should not match", in)
		}
	}
}

func TestLearnCombatSkillByBookName_LearnsLevelOne(t *testing.T) {
	char := &domainchar.Character{ID: 1, ClassID: 4, Level: 50}
	service := newCombatBookTestService(t, char)

	learned, template, err := service.LearnCombatSkillByBookName(context.Background(), char.ID, "Sách Kỹ Năng - Viêm Bạo")
	if err != nil {
		t.Fatalf("LearnCombatSkillByBookName() error = %v", err)
	}
	if learned.SkillID != 1840 || template.ID != 1840 || learned.Level != 1 {
		t.Fatalf("learned skill = %d level %d, want 1840 level 1", learned.SkillID, learned.Level)
	}

	_, _, err = service.LearnCombatSkillByBookName(context.Background(), char.ID, "Sách Kỹ Năng - Viêm Bạo")
	if !pkgerrors.Is(err, pkgerrors.ErrAlreadyExists) {
		t.Fatalf("second learn error = %v, want ErrAlreadyExists", err)
	}
}

func TestLearnCombatSkillByBookName_RejectsWrongClass(t *testing.T) {
	char := &domainchar.Character{ID: 1, ClassID: 1, Level: 50}
	service := newCombatBookTestService(t, char)

	_, _, err := service.LearnCombatSkillByBookName(context.Background(), char.ID, "Sách Kỹ Năng - Viêm Bạo")
	if !pkgerrors.Is(err, pkgerrors.ErrInvalidInput) {
		t.Fatalf("error = %v, want ErrInvalidInput", err)
	}
}

func TestLearnCombatSkillByBookName_RejectsLowLevel(t *testing.T) {
	char := &domainchar.Character{ID: 1, ClassID: 4, Level: 5}
	service := newCombatBookTestService(t, char)

	_, _, err := service.LearnCombatSkillByBookName(context.Background(), char.ID, "Sách Kỹ Năng - Viêm Bạo")
	if !pkgerrors.Is(err, pkgerrors.ErrInsufficientLevel) {
		t.Fatalf("error = %v, want ErrInsufficientLevel", err)
	}
}

func TestLearnCombatSkillByBookName_UnknownBook(t *testing.T) {
	char := &domainchar.Character{ID: 1, ClassID: 4, Level: 50}
	service := newCombatBookTestService(t, char)

	_, _, err := service.LearnCombatSkillByBookName(context.Background(), char.ID, "Sách Kỹ Năng - Luyện Tốc Độ Sơ Cấp 1")
	if !errors.Is(err, ErrCombatSkillBookNotFound) {
		t.Fatalf("error = %v, want ErrCombatSkillBookNotFound", err)
	}
}

func newCombatBookTestService(t *testing.T, char *domainchar.Character) *Service {
	t.Helper()

	manager := gamedata.NewManager(nil, zap.NewNop())
	raw := []json.RawMessage{}
	for _, v := range []map[string]interface{}{
		{"id": 1841, "name": "Viêm Bạo", "kind": 1, "use_env": 0, "level": 2, "req_level": 15, "req_class": "|4|", "code_name": "SKILL114031", "type": 4},
		{"id": 1840, "name": "Viêm Bạo", "kind": 1, "use_env": 0, "level": 1, "req_level": 10, "req_class": "|4|", "code_name": "SKILL114031", "type": 4},
		{"id": 40601, "name": "Viêm Bạo!", "kind": 1, "use_env": 0, "level": 1, "req_level": 10, "req_class": "|4@|", "code_name": "SKILL1000406", "type": 4},
	} {
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}
		raw = append(raw, data)
	}
	if err := manager.GetCache().LoadTable(models.TableSkill, raw); err != nil {
		t.Fatalf("LoadTable(TableSkill) error = %v", err)
	}

	service := NewService(newLifeSkillTestRepo(), zap.NewNop())
	service.SetCharacterRepository(&lifeSkillTestCharacterRepo{char: char})
	service.SetGameDataManager(manager)
	return service
}
