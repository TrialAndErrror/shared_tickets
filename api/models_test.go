package main

import "testing"

func TestSyncStatusFollowsParts(t *testing.T) {
	tk := &Ticket{Status: "In Review", Parts: []Part{{Owner: "a", Done: true}, {Owner: "b"}}}
	tk.sync("x")
	if tk.Status != "In Review" || tk.Complete {
		t.Fatalf("not all done should leave status alone, got %q", tk.Status)
	}
	tk.Parts[1].Done = true
	tk.sync("x")
	if tk.Status != "Done" || !tk.Complete || tk.CompletedAt == nil {
		t.Fatalf("all done should complete, got %q", tk.Status)
	}
	tk.Parts[0].Done = false
	tk.sync("x")
	if tk.Status != "In Progress" || tk.Complete || tk.CompletedAt != nil {
		t.Fatalf("reopen should go back to In Progress, got %q", tk.Status)
	}
	if n := len(tk.History); n != 2 {
		t.Fatalf("want 2 status events, got %d", n)
	}
}

func TestNormalizeLegacy(t *testing.T) {
	a := &Ticket{Complete: true}
	a.normalize()
	b := &Ticket{}
	b.normalize()
	if a.Status != "Done" || b.Status != "Not Started" {
		t.Fatalf("got %q / %q", a.Status, b.Status)
	}
	empty := &Ticket{Status: "Done"} // no parts: stays Done
	empty.sync("")
	if empty.Status != "Done" {
		t.Fatal("partless Done ticket must stay Done")
	}
}
