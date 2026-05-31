# Debug Session: distributor-list-null-fields

## Status: [OPEN]

## Problem Description
- **Symptoms**: `api/admin/distributor/list` returns `total: 1` but all fields in the `list` are `null`.
- **Expected**: Fields should contain data from the `dealer` table.

## Hypotheses
- **H1 (Case Sensitivity)**: Database returns uppercase keys (e.g. "ID") but code uses lowercase ("id").
- **H2 (GoFrame Scan Behavior)**: `Scan(&list)` populates with `*gvar.Var` which results in `null` when mapped/JSON encoded.
- **H3 (Data Mapping Logic)**: `getMapValue` fails to find any of the provided keys.

## Workflow Progress
1. [x] Propose hypotheses
2. [x] Initialize debug file
3. [ ] Start debug server
4. [ ] Instrument code
5. [ ] Reproduce & collect logs
6. [ ] Analyze evidence
7. [ ] Fix bug
8. [ ] Verify fix
9. [ ] Cleanup

## Logs & Evidence
- **Log Observation**: `RAW_LIST_FROM_SCAN: [null]` (Backend server output).
- **Analysis**: `m.Scan(&list)` where `list` is `[]map[string]interface{}` does not populate the maps, resulting in a slice containing a `nil` map. When the mapping loop runs, `item["id"]` on a `nil` map returns `nil`, which serializes to `null` in JSON.

## Root Cause Confirmed
- `Scan` usage is incorrect for `[]map[string]interface{}`.

## Fix Strategy
- Change `m.Scan(&list)` to `m.All()` and use `list.List()` or process the `Result` directly.
- Use GoFrame's `Record` helper methods for safer type conversion.
