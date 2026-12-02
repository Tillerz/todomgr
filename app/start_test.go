package main

import "testing"

// The optional start day of a todo with a progress count: the pace and the forecast count from it.
func TestStartField(t *testing.T) {
	a := testServer(t)
	id := a.call(201, "POST", "/api/nodes", map[string]any{"name": "WorldEmber", "deadline": "2027-01-02T19:00"})["id"].(string)
	patch := func(code int, f map[string]any) { t.Helper(); a.call(code, "PATCH", "/api/nodes/"+id, f) }
	start := func() any { return a.call(200, "GET", "/api/nodes/"+id, nil)["start"] }

	patch(200, map[string]any{"start": "2026-11-08"})
	if start() != "2026-11-08" {
		t.Errorf("start: %v", start())
	}
	patch(400, map[string]any{"start": "soon"})
	patch(400, map[string]any{"start": "2026-13-40"})
	patch(400, map[string]any{"start": "2026-11-08T10:00"})
	patch(400, map[string]any{"start": "2027-01-03"})                           // after the deadline
	patch(400, map[string]any{"deadline": "2026-11-01"})                        // a deadline before the start
	patch(200, map[string]any{"start": "2027-01-02"})                           // the day of the deadline is fine
	patch(200, map[string]any{"deadline": "2027-02-01", "start": "2027-01-15"}) // both at once, in any order
	if start() != "2027-01-15" {
		t.Errorf("start after both: %v", start())
	}
	patch(200, map[string]any{"start": ""})
	if start() != "" {
		t.Errorf("start not cleared: %v", start())
	}
}
