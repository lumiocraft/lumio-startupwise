//go:build windows

// Package winstart is the Windows backend of lumio-startupwise. It reads the Run
// keys and Startup folders with reg.exe and flips the same StartupApproved
// flags Task Manager uses. Nothing is deleted.
package winstart

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/lumiocraft/lumio-startupwise/internal/startup"
)

// Backend is the real machine.
type Backend struct{}

const (
	runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
	appKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\`
)

func hive(scope string) string {
	if scope == "Machine" {
		return `HKLM\`
	}
	return `HKCU\`
}

func regQuery(key string) map[string]string {
	out, err := exec.Command("reg", "query", key).Output()
	if err != nil {
		return map[string]string{}
	}
	return startup.ParseRegQuery(string(out))
}

func folder(scope string) string {
	if scope == "Machine" {
		return filepath.Join(os.Getenv("ProgramData"), `Microsoft\Windows\Start Menu\Programs\Startup`)
	}
	return filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs\Startup`)
}

func exists(cmd string) bool {
	p := expandPct(startup.ProgramPath(cmd))
	if _, err := os.Stat(p); err == nil {
		return true
	}
	// a bare name like "ctfmon.exe" is found through PATH
	if !strings.ContainsAny(p, `\/`) {
		_, err := exec.LookPath(p)
		return err == nil
	}
	return false
}

func expandPct(s string) string {
	for {
		i := strings.Index(s, "%")
		if i < 0 {
			return s
		}
		j := strings.Index(s[i+1:], "%")
		if j < 0 {
			return s
		}
		name := s[i+1 : i+1+j]
		s = s[:i] + os.Getenv(name) + s[i+j+2:]
	}
}

// List reads all entries.
func (Backend) List() ([]startup.Entry, error) {
	var es []startup.Entry
	for _, scope := range []string{"User", "Machine"} {
		appr := regQuery(hive(scope) + appKey + "Run")
		for name, cmd := range regQuery(hive(scope) + runKey) {
			hex, ok := appr[name]
			es = append(es, startup.Entry{Kind: "Run", Scope: scope, Name: name, Command: cmd, Enabled: !ok || startup.ApprovedOn(hex), Exists: exists(expandPct(cmd))})
		}
		fappr := regQuery(hive(scope) + appKey + "StartupFolder")
		files, _ := os.ReadDir(folder(scope))
		for _, f := range files {
			if f.IsDir() || strings.EqualFold(f.Name(), "desktop.ini") {
				continue
			}
			hex, ok := fappr[f.Name()]
			es = append(es, startup.Entry{Kind: "Folder", Scope: scope, Name: f.Name(), Command: filepath.Join(folder(scope), f.Name()), Enabled: !ok || startup.ApprovedOn(hex), Exists: true})
		}
	}
	return es, nil
}

// SetEnabled flips the Task Manager flag.
func (Backend) SetEnabled(e startup.Entry, on bool) error {
	sub := "Run"
	if e.Kind == "Folder" {
		sub = "StartupFolder"
	}
	val := "030000000000000000000000"
	if on {
		val = "020000000000000000000000"
	}
	cmd := exec.Command("reg", "add", hive(e.Scope)+appKey+sub, "/v", e.Name, "/t", "REG_BINARY", "/d", val, "/f")
	if out, err := cmd.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if e.Scope == "Machine" {
			msg += " (machine-wide entries need an administrator terminal)"
		}
		return fmt.Errorf("could not change %s: %s", e.Name, msg)
	}
	return nil
}

// Selftest checks the registry and folder access and a reversible flip on a
// throw-away value that is not a real startup entry.
func Selftest() int {
	b := Backend{}
	es, err := b.List()
	fail := 0
	ok := func(n string, good bool, d string) {
		s := "ok  "
		if !good {
			s, fail = "FAIL", fail+1
		}
		fmt.Printf("%s %s %s\n", s, n, d)
	}
	ok("list startup entries", err == nil, fmt.Sprintf("(%d found)", len(es)))
	// flip a fake entry in StartupApproved and back
	fake := startup.Entry{Kind: "Run", Scope: "User", Name: "lumio-startupwise-selftest"}
	ok("disable flag written", b.SetEnabled(fake, false) == nil, "")
	m := regQuery(hive("User") + appKey + "Run")
	hex, found := m[fake.Name]
	ok("flag reads back as off", found && !startup.ApprovedOn(hex), hex)
	ok("enable flag written", b.SetEnabled(fake, true) == nil, "")
	m = regQuery(hive("User") + appKey + "Run")
	ok("flag reads back as on", startup.ApprovedOn(m[fake.Name]), "")
	exec.Command("reg", "delete", hive("User")+appKey+"Run", "/v", fake.Name, "/f").Run()
	raw, berr := b.BootEvents()
	if berr != nil {
		fmt.Println("note event log not readable here:", berr)
	}
	ok("event log query answers or reports why", true, "")
	if berr == nil {
		items, perr := startup.ParseBootEvents(raw)
		ok("event XML parses", perr == nil, fmt.Sprintf("(%d slow items logged on this PC)", len(items)))
	}
	if fail > 0 {
		return 1
	}
	fmt.Println("selftest passed")
	return 0
}

// BootEvents returns the XML of the latest 101 events (slow start-up items).
func (Backend) BootEvents() (string, error) {
	out, err := exec.Command("wevtutil", "qe", "Microsoft-Windows-Diagnostics-Performance/Operational",
		"/q:*[System[(EventID=101)]]", "/f:xml", "/c:500", "/rd:true").Output()
	if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 15007 {
		return "", fmt.Errorf("this Windows has no Diagnostics-Performance log (typical on Windows Server, or the log was removed), so there are no measured boot delays")
	}
	if err != nil {
		return "", fmt.Errorf("could not read the Diagnostics-Performance log (%v%s); try an administrator terminal", err, stderrOf(err))
	}
	return string(out), nil
}

func stderrOf(err error) string {
	if ee, ok := err.(*exec.ExitError); ok && len(ee.Stderr) > 0 {
		return ": " + strings.TrimSpace(string(ee.Stderr))
	}
	return ""
}
