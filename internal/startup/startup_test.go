package startup

import (
	"errors"
	"strings"
	"testing"
)

type fake struct {
	es  []Entry
	err error
}

func (f *fake) List() ([]Entry, error) { return append([]Entry(nil), f.es...), nil }
func (f *fake) SetEnabled(e Entry, on bool) error {
	if f.err != nil {
		return f.err
	}
	for i := range f.es {
		if f.es[i].Key() == e.Key() {
			f.es[i].Enabled = on
		}
	}
	return nil
}

func sample() *fake {
	return &fake{es: []Entry{
		{Kind: "Run", Scope: "User", Name: "OneDrive", Command: `"C:\Program Files\OneDrive\OneDrive.exe" /background`, Enabled: true, Exists: true},
		{Kind: "Run", Scope: "User", Name: "Updater", Command: `C:\Users\a\AppData\Local\Temp\up.exe`, Enabled: true, Exists: false},
		{Kind: "Folder", Scope: "User", Name: "Notes.lnk", Command: `C:\x\Notes.exe`, Enabled: false, Exists: true},
	}}
}

func TestParseRegQuery(t *testing.T) {
	out := "\r\nHKEY_CURRENT_USER\\Software\\Microsoft\\Windows\\CurrentVersion\\Run\r\n    OneDrive    REG_SZ    \"C:\\a b\\OneDrive.exe\" /background\r\n    My App    REG_EXPAND_SZ    %APPDATA%\\x.exe\r\n"
	m := ParseRegQuery(out)
	if m["OneDrive"] != `"C:\a b\OneDrive.exe" /background` || m["My App"] != `%APPDATA%\x.exe` || len(m) != 2 {
		t.Fatalf("%v", m)
	}
}

func TestApprovedAndPath(t *testing.T) {
	if ApprovedOn("0300000000000000000000") || !ApprovedOn("0200000000") || !ApprovedOn("") || !ApprovedOn("0600") {
		t.Error("approved")
	}
	if ProgramPath(`"C:\a b\x.exe" -q`) != `C:\a b\x.exe` || ProgramPath(`C:\a\x.exe /s`) != `C:\a\x.exe` {
		t.Error("path")
	}
}

func TestFlags(t *testing.T) {
	f := Flags(sample().es[1])
	if len(f) != 2 {
		t.Fatalf("%v", f)
	}
	if len(Flags(Entry{Command: `powershell -w hidden -enc AAA`, Exists: true})) != 1 {
		t.Error("powershell")
	}
}

func rw() (func(string, []byte) error, func(string) ([]byte, error), map[string][]byte) {
	files := map[string][]byte{}
	return func(n string, b []byte) error { files[n] = b; return nil },
		func(n string) ([]byte, error) {
			if b, ok := files[n]; ok {
				return b, nil
			}
			return nil, errors.New("no file")
		}, files
}

func TestDisableEnableRestore(t *testing.T) {
	f := sample()
	w, r, files := rw()
	o := Options{Cmd: "disable", Target: "updater", Backup: "b.json"}
	out, code := Run(o, f, w, r)
	if code != 0 || !strings.Contains(out, "Backup saved") || files["b.json"] == nil || f.es[1].Enabled {
		t.Fatalf("%d %s", code, out)
	}
	out, _ = Run(Options{Cmd: "disable", Target: "updater"}, f, w, r)
	if !strings.Contains(out, "already off") {
		t.Error(out)
	}
	// restore puts it back
	out, code = Run(Options{Cmd: "restore", Target: "b.json"}, f, w, r)
	if code != 0 || !f.es[1].Enabled || !strings.Contains(out, "restored 1") {
		t.Fatalf("%d %s", code, out)
	}
	Run(Options{Cmd: "enable", Target: "Notes"}, f, w, r)
	if !f.es[2].Enabled {
		t.Error("enable")
	}
}

func TestNoBackupNoChange(t *testing.T) {
	f := sample()
	bad := func(string, []byte) error { return errors.New("disk full") }
	_, code := Run(Options{Cmd: "disable", Target: "1"}, f, bad, nil)
	if code != 2 || !f.es[0].Enabled && !f.es[1].Enabled {
		t.Fatal("changed without a backup")
	}
}

func TestFindAndArgs(t *testing.T) {
	es := sample().es
	if _, err := Find(es, "9"); err == nil {
		t.Error("range")
	}
	if _, err := Find(es, "e"); err == nil || !strings.Contains(err.Error(), "matches") {
		t.Error("ambiguous", err)
	}
	if _, err := ParseArgs([]string{"disable"}); err == nil {
		t.Error("missing arg")
	}
	o, err := ParseArgs([]string{"--json", "disable", "x", "--backup", "f"})
	if err != nil || o.Cmd != "disable" || o.Backup != "f" || !o.JSON {
		t.Error(o, err)
	}
}

func TestTable(t *testing.T) {
	es := sample().es
	Sort(es)
	tb := Table(es)
	if !strings.Contains(tb, "! program missing") || !strings.Contains(tb, "3 entries, 2 start") {
		t.Error(tb)
	}
}

func TestSecondDisableKeepsFirstBackup(t *testing.T) {
	f := sample()
	w, r, files := rw()
	Run(Options{Cmd: "disable", Target: "OneDrive", Backup: "b.json"}, f, w, r)
	Run(Options{Cmd: "disable", Target: "Updater", Backup: "b.json"}, f, w, r)
	if f.es[0].Enabled || f.es[1].Enabled {
		t.Fatal("both should be off")
	}
	out, code := Run(Options{Cmd: "restore", Target: "b.json"}, f, w, r)
	if code != 0 || !f.es[0].Enabled || !f.es[1].Enabled {
		t.Fatalf("restore lost the first state: %s %v", out, files["b.json"] == nil)
	}
}
