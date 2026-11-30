# Movement & Position

Position update RPC: `udcp(posX, posY, centerX, centerY, dir, moveInfo)`. Speed validation: `distance * 1000 / elapsedTime` compared against `serverSpeedThreshold` (~300 units/sec).

## Map transition through gates (`sceneChange`)

Client calls `sceneChange(gateInstanceId)` when the player stops on a transport gate (TBL_SCENEITEM_INSTANCE, tid 38). `GetTeleportDestination` (`internal/application/scene/teleport.go`) resolves the arrival point:

1. `from` links to the partner gate; the player lands at the partner gate position +100/+100.
2. If `from` is 0/NULL or points to a missing gate, the gate name (trimmed) is matched against TBL_MAP names, excluding the source map. Exactly one match → the player lands at that map's safe point.
3. Otherwise the gate stays unresolved and `sceneChange` returns `ErrInvalidArgs` without `onSceneEnter`.

Data state (2026-11-30): 147 transport gates; 4 missing pairs were linked in the seed (762↔768, 1455↔1456, 1723↔1728, 3471↔3472). 18 one-way gates use the safe point fallback. 33 gates stay unresolved: the maze gates on maps 502 and 602 (names like "Quang Linh Trận", "Ma Trận Quang") and gate 811 ("Tên", map 300). Those need maze-specific destination logic.
