package main

import (
	"strings"
	"testing"
	"time"
)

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
	patch(400, map[string]any{"start": "2026-11-08T25:00"})
	patch(200, map[string]any{"start": "2026-11-08T10:00"}) // with a time
	if start() != "2026-11-08T10:00" {
		t.Errorf("start with a time: %v", start())
	}
	patch(400, map[string]any{"start": "2027-01-02T20:00"}) // same day as the deadline (19:00), but later
	patch(200, map[string]any{"start": "2027-01-02T18:00"})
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

// Quick Add: start:fri sets the start day of a todo; a start after the deadline, or on an idea, stays in the name.
func TestQuickStart(t *testing.T) {
	now := time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC) // a Monday
	name, f := parseQuick("Write start:fri due:+10d #wa", now)
	if name != "Write" || f["start"] != "2026-11-06" || f["deadline"] != "2026-11-12" {
		t.Errorf("start and due: %q %v", name, f)
	}
	if _, f := parseQuick("Write start:2026-11-20", now); f["start"] != "2026-11-20" {
		t.Errorf("start without a deadline: %v", f)
	}
	name, f = parseQuick("Write start:fri/9:30 due:+10d", now)
	if name != "Write" || f["start"] != "2026-11-06T09:30" {
		t.Errorf("start with a time: %q %v", name, f)
	}
	name, f = parseQuick("Write start:fri/25:00", now)
	if name != "Write start:fri/25:00" || f["start"] != nil {
		t.Errorf("a bad time: %q %v", name, f)
	}
	name, f = parseQuick("Write due:2026-11-06 at:09:00 start:fri/10:00", now)
	if name != "Write start:fri/10:00" || f["start"] != nil {
		t.Errorf("start later on the day of the deadline: %q %v", name, f)
	}
	name, f = parseQuick("Write due:+3d start:+5d", now)
	if name != "Write start:+5d" || f["start"] != nil {
		t.Errorf("start after the deadline: %q %v", name, f)
	}
	name, f = parseQuick("? Podcast start:fri", now)
	if name != "Podcast start:fri" || f["start"] != nil {
		t.Errorf("start on an idea: %q %v", name, f)
	}
	name, f = parseQuick("Write start:never", now)
	if name != "Write start:never" || f["start"] != nil {
		t.Errorf("a word that is no date: %q %v", name, f)
	}
}

// CSV: the start day is exported and comes back; a start after the deadline is not imported (it goes to the notes).
func TestStartCSV(t *testing.T) {
	st, _ := testStore(t)
	mustCreate(t, st, "WorldEmber", "", map[string]any{"deadline": "2027-01-02T19:00", "start": "2026-11-08T10:00"})
	csv := st.ExportCSV(true)
	if !strings.Contains(string(csv), ",deadline,start,reminder,") || !strings.Contains(string(csv), "2027-01-02T19:00,2026-11-08T10:00,") {
		t.Fatalf("export lacks the start column:\n%s", csv)
	}
	st2, _ := testStore(t)
	res, err := st2.ImportEntries("test", "csv", "plan.csv", csv)
	if err != nil {
		t.Fatal(err)
	}
	if x := importedKids(t, st2, str(res["id"]))["WorldEmber"]; x == nil || x.S("start") != "2026-11-08T10:00" || x.S("deadline") != "2027-01-02T19:00" {
		t.Errorf("start not kept: %v", x)
	}
	late := "name,deadline,start\nTask,2026-12-01,2026-12-05\n"
	st3, _ := testStore(t)
	res, err = st3.ImportEntries("test", "csv", "late.csv", []byte(late))
	if err != nil {
		t.Fatal(err)
	}
	if x := importedKids(t, st3, str(res["id"]))["Task"]; x == nil || x.S("start") != "" || !strings.Contains(x.S("notes"), "Start: 2026-12-05") {
		t.Errorf("a start after the deadline: %v", x)
	}
}

// at: takes a real time of day; 25:00 or 9:60 stay in the name, as with any word Quick Add cannot read.
func TestQuickAtRange(t *testing.T) {
	now := time.Date(2026, 11, 2, 8, 0, 0, 0, time.UTC)
	for _, bad := range []string{"at:25:00", "at:24:00", "at:9:60"} {
		name, f := parseQuick("Call Anna "+bad, now)
		if name != "Call Anna "+bad || f["deadline"] != nil {
			t.Errorf("%s: %q %v", bad, name, f)
		}
	}
	if name, f := parseQuick("Call Anna at:9:05", now); name != "Call Anna" || f["deadline"] != "2026-11-02T09:05" {
		t.Errorf("at:9:05: %q %v", name, f)
	}
}
