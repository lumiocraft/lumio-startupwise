package startup

import (
	"strings"
	"testing"
)

const ev = `<Event xmlns='http://schemas.microsoft.com/win/2004/08/events/event'><System><Provider Name='Microsoft-Windows-Diagnostics-Performance'/><EventID>101</EventID><TimeCreated SystemTime='2026-11-20T07:53:28.8037725Z'/></System><EventData><Data Name='Name'>OneDrive.exe</Data><Data Name='FriendlyName'>Microsoft OneDrive</Data><Data Name='Path'>C:\Program Files\Microsoft OneDrive\OneDrive.exe</Data><Data Name='TotalTime'>9658</Data><Data Name='DegradationTime'>8658</Data></EventData></Event>
<Event xmlns='http://schemas.microsoft.com/win/2004/08/events/event'><System><TimeCreated SystemTime='2026-11-25T07:00:00Z'/></System><EventData><Data Name='Name'>onedrive.exe</Data><Data Name='TotalTime'>5000</Data><Data Name='DegradationTime'>3000</Data></EventData></Event>
<Event xmlns='http://schemas.microsoft.com/win/2004/08/events/event'><System><TimeCreated SystemTime='2026-11-25T07:00:00Z'/></System><EventData><Data Name='Name'>Teams.exe</Data><Data Name='TotalTime'>2000</Data><Data Name='DegradationTime'>900</Data></EventData></Event>
<Event xmlns='http://schemas.microsoft.com/win/2004/08/events/event'><System><TimeCreated SystemTime='2026-11-25T07:00:00Z'/></System><EventData><Data Name='Other'>x</Data></EventData></Event>`

func TestParseBootEvents(t *testing.T) {
	items, err := ParseBootEvents("<?xml version='1.0'?>" + ev)
	if err != nil || len(items) != 2 {
		t.Fatalf("%v %+v", err, items)
	}
	o := items[0]
	if o.Name != "OneDrive.exe" || o.Count != 2 || o.AvgDeg != 5829 && o.AvgDeg != 5830 || o.MaxTotal != 9658 || o.Friendly != "Microsoft OneDrive" {
		t.Errorf("%+v", o)
	}
	if o.AvgTotal != 7329 {
		t.Errorf("avg total %d", o.AvgTotal)
	}
	if o.Last.Format("2006-01-02") != "2026-11-25" {
		t.Error("last", o.Last)
	}
}

func TestParseBootEventsEmptyAndBad(t *testing.T) {
	if it, err := ParseBootEvents(""); err != nil || len(it) != 0 {
		t.Error("empty", err)
	}
	if _, err := ParseBootEvents("<Event><broken"); err == nil {
		t.Error("bad xml accepted")
	}
	if !strings.Contains(BootTable(nil, nil), "has not logged") {
		t.Error("empty table")
	}
}

func TestMatchAndTables(t *testing.T) {
	items, _ := ParseBootEvents(ev)
	es := sample().es
	es[0].Command = `"C:\Program Files\OneDrive\OneDrive.exe" /background`
	m, ok := Match(es[0], items)
	if !ok || m.Name != "OneDrive.exe" {
		t.Fatal("match")
	}
	bt := BootTable(items, es)
	if !strings.Contains(bt, "yes, #1") || !strings.Contains(bt, "Teams.exe") || !strings.Contains(bt, "SLOWER") {
		t.Errorf("\n%s", bt)
	}
	if !strings.Contains(Table(es, items...), "Windows measured +5.8s") {
		t.Errorf("\n%s", Table(es, items...))
	}
}

type bootFake struct {
	*fake
	raw string
	err error
}

func (b bootFake) BootEvents() (string, error) { return b.raw, b.err }

func TestBootCommand(t *testing.T) {
	f := bootFake{fake: sample(), raw: ev}
	w, r, _ := rw()
	out, code := Run(Options{Cmd: "boot"}, f, w, r)
	if code != 0 || !strings.Contains(out, "OneDrive.exe") {
		t.Fatalf("%d %s", code, out)
	}
	_, code = Run(Options{Cmd: "boot"}, sample(), w, r)
	if code != 2 {
		t.Error("needs a Booter")
	}
	out, code = Run(Options{Cmd: "list"}, f, w, r)
	if code != 0 || !strings.Contains(out, "measured") {
		t.Error("list should show measured delay\n" + out)
	}
}
