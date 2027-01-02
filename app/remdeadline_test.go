package main

import (
	"testing"
	"time"
)

// A reminder has one date: a deadline becomes that date and does not stay behind, hidden.
func TestReminderHasNoDeadline(t *testing.T) {
	a := testServer(t)
	want := func(what string, n map[string]any, rem string) {
		t.Helper()
		if n["reminder"] != rem || n["deadline"] != "" {
			t.Errorf("%s: reminder %v (want %s), deadline %v", what, n["reminder"], rem, n["deadline"])
		}
	}
	n := a.call(201, "POST", "/api/nodes", map[string]any{"name": "Parcel", "kind": "reminder", "deadline": "2040-01-31"})
	want("create", n, "2040-01-31")
	id := "/api/nodes/" + n["id"].(string)
	want("patch", a.call(200, "PATCH", id, map[string]any{"deadline": "2040-02-01"}), "2040-02-01")
	want("both", a.call(200, "PATCH", id, map[string]any{"deadline": "2040-02-01", "reminder": "2040-03-01"}), "2040-03-01")
	// an end from an earlier life as an event, now before the start
	a.call(200, "PATCH", id, map[string]any{"end": "2040-03-02"})
	a.call(200, "PATCH", id, map[string]any{"kind": "todo", "reminder": "", "deadline": "2041-01-01"})
	n = a.call(200, "PATCH", id, map[string]any{"kind": "reminder"})
	want("back to a reminder", n, "2041-01-01")
	if n["end"] != "" {
		t.Errorf("old end stayed: %v", n["end"])
	}
}

// Data of 0.13.0 and older can have reminders with a hidden deadline.
func TestOldReminderDeadlineIsRepaired(t *testing.T) {
	db, _, _, err := parseDB([]byte(`{"schema":1,"nodes":{"root":{"id":"root","name":"root","children":["a","b","c","d"]},
"a":{"id":"a","name":"Future","kind":"reminder","status":"set","parent":"root","children":[],"deadline":"2040-01-31","reminder":""},
"b":{"id":"b","name":"Past","kind":"reminder","status":"set","parent":"root","children":[],"deadline":"2020-01-31","reminder":""},
"c":{"id":"c","name":"Own date","kind":"reminder","status":"set","parent":"root","children":[],"deadline":"2040-01-31","reminder":"2040-05-05"},
"d":{"id":"d","name":"Todo","kind":"todo","status":"open","parent":"root","children":[],"deadline":"2040-01-31","reminder":""}}}`))
	if err != nil {
		t.Fatal(err)
	}
	for id, w := range map[string][2]string{"a": {"2040-01-31", ""}, "b": {"2020-01-31", ""}, "c": {"2040-05-05", ""}, "d": {"", "2040-01-31"}} {
		if n := db.Nodes[id]; n.S("reminder") != w[0] || n.S("deadline") != w[1] {
			t.Errorf("%s: reminder %q, deadline %q, want %q", n.S("name"), n.S("reminder"), n.S("deadline"), w)
		}
	}
	if changed, _ := stepReminder(db.Nodes["b"], time.Now(), time.Local); changed {
		t.Error("a repaired reminder of the past pops up")
	}
}
