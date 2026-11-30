// Teleport gate resolution for sceneChange.
// A transport gate (TBL_SCENEITEM_INSTANCE) links to its partner gate through
// the "from" field; the player lands at the partner gate position +100/+100.
// When "from" is missing or broken, the gate name usually equals the
// destination map name, so the map is resolved by name and the player lands
// at that map's safe point. Gates whose name matches no single other map
// (maze rooms, placeholder names) stay unresolved and return nil.
package scene

import (
	"strings"

	"go.uber.org/zap"
)

type TeleportDestination struct {
	MapID int
	X     int
	Y     int
}

const gateArrivalOffset = 100

func (s *Service) GetTeleportDestination(sourceGateID int) (*TeleportDestination, error) {
	if s.gameDataManager == nil {
		s.logger.Warn("Game data manager not set, cannot lookup teleport destination")
		return nil, nil
	}

	sourceGate := s.gameDataManager.GetSceneItemInstance(sourceGateID)
	if sourceGate == nil {
		s.logger.Warn("Source gate not found",
			zap.Int("source_gate_id", sourceGateID))
		return nil, nil
	}

	destGateID := int(sourceGate.From)
	if destGateID != 0 {
		destGate := s.gameDataManager.GetSceneItemInstance(destGateID)
		if destGate != nil && int(destGate.PosMapID) != 0 {
			dest := &TeleportDestination{
				MapID: int(destGate.PosMapID),
				X:     int(destGate.PosX) + gateArrivalOffset,
				Y:     int(destGate.PosY) + gateArrivalOffset,
			}
			s.logger.Debug("Looked up teleport destination",
				zap.Int("source_gate_id", sourceGateID),
				zap.Int("dest_gate_id", destGateID),
				zap.Int("dest_map", dest.MapID),
				zap.Int("dest_x", dest.X),
				zap.Int("dest_y", dest.Y))
			return dest, nil
		}
		s.logger.Warn("Destination gate not found or has no map",
			zap.Int("source_gate_id", sourceGateID),
			zap.Int("dest_gate_id", destGateID))
	}

	destMapID := s.findGateTargetMapByName(sourceGate.Name, int(sourceGate.PosMapID))
	if destMapID == 0 {
		s.logger.Warn("Gate has no 'from' link and its name matches no map",
			zap.Int("source_gate_id", sourceGateID),
			zap.String("gate_name", sourceGate.Name),
			zap.Int("source_map", int(sourceGate.PosMapID)))
		return nil, nil
	}

	x, y := s.GetSafePoint(destMapID)
	s.logger.Warn("Gate has no 'from' link, using destination map safe point",
		zap.Int("source_gate_id", sourceGateID),
		zap.String("gate_name", sourceGate.Name),
		zap.Int("dest_map", destMapID),
		zap.Int("dest_x", x),
		zap.Int("dest_y", y))

	return &TeleportDestination{MapID: destMapID, X: x, Y: y}, nil
}

func (s *Service) findGateTargetMapByName(gateName string, sourceMapID int) int {
	name := strings.TrimSpace(gateName)
	if name == "" {
		return 0
	}

	found := 0
	for _, m := range s.gameDataManager.GetAllMaps() {
		if m == nil || int(m.ID) == sourceMapID || strings.TrimSpace(m.Name) != name {
			continue
		}
		if found != 0 {
			return 0
		}
		found = int(m.ID)
	}
	return found
}
