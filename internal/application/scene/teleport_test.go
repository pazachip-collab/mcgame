// Tests for gate destination lookup: linked "from" gates, the map-name
// safe point fallback, and gates that cannot be resolved.
package scene

import (
	"encoding/json"
	"testing"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func newTeleportTestService(t *testing.T) *Service {
	t.Helper()
	manager := gamedata.NewManager(nil, zap.NewNop())

	gates := []models.SceneitemInstanceTemplate{
		{ID: 732, Name: "Đông Xuất Vân", PosMapID: 1, From: 733, PosX: 1649, PosY: 1306, Tid: 38},
		{ID: 733, Name: "Xuất Vân Thôn", PosMapID: 2, From: 732, PosX: 120, PosY: 63, Tid: 38},
		{ID: 757, Name: "Xuất Vân Thôn", PosMapID: 3, From: 0, PosX: 53, PosY: 1094, Tid: 38},
		{ID: 3472, Name: "Đăng Vân Địa ", PosMapID: 21, From: 0, PosX: 10, PosY: 10, Tid: 38},
		{ID: 811, Name: "Tên", PosMapID: 300, From: 0, PosX: 3408, PosY: 1905, Tid: 38},
		{ID: 900, Name: "Gate", PosMapID: 1, From: 999, PosX: 1, PosY: 1, Tid: 38},
	}
	maps := []models.MapTemplate{
		{ID: 1, Name: "Xuất Vân Thôn", SafeX: 1000, SafeY: 900},
		{ID: 2, Name: "Đông Xuất Vân", SafeX: 500, SafeY: 400},
		{ID: 3, Name: "Vân Đài", SafeX: 1000, SafeY: 1000},
		{ID: 21, Name: "Chỉ Phong Cốc", SafeX: 1420, SafeY: 1060},
		{ID: 44, Name: "Đăng Vân Địa", SafeX: 1500, SafeY: 800},
	}

	loadTable(t, manager, models.TableSceneitemInstance, gates)
	loadTable(t, manager, models.TableMap, maps)

	svc := NewService(nil, nil, nil, nil, zap.NewNop())
	svc.SetGameDataManager(manager)
	return svc
}

func loadTable[T any](t *testing.T, manager *gamedata.Manager, table string, rows []T) {
	t.Helper()
	raw := make([]json.RawMessage, 0, len(rows))
	for i := range rows {
		b, err := json.Marshal(rows[i])
		if err != nil {
			t.Fatalf("marshal %s row: %v", table, err)
		}
		raw = append(raw, b)
	}
	if err := manager.GetCache().LoadTable(table, raw); err != nil {
		t.Fatalf("load %s: %v", table, err)
	}
}

func TestGetTeleportDestination(t *testing.T) {
	svc := newTeleportTestService(t)

	tests := []struct {
		name   string
		gateID int
		want   *TeleportDestination
	}{
		{"linked gate uses partner gate position", 732, &TeleportDestination{MapID: 2, X: 220, Y: 163}},
		{"missing from falls back to map safe point", 757, &TeleportDestination{MapID: 1, X: 1000, Y: 900}},
		{"gate name with trailing space still matches", 3472, &TeleportDestination{MapID: 44, X: 1500, Y: 800}},
		{"broken from link falls back by name and fails without match", 900, nil},
		{"placeholder name stays unresolved", 811, nil},
		{"unknown gate", 123456, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.GetTeleportDestination(tt.gateID)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.want == nil {
				if got != nil {
					t.Fatalf("want nil, got %+v", got)
				}
				return
			}
			if got == nil || *got != *tt.want {
				t.Fatalf("want %+v, got %+v", tt.want, got)
			}
		})
	}
}
