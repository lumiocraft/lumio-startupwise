// Package startup is the portable core of lumio-startupwise: it parses the
// registry listings, ranks entries, and runs the list, disable, enable and
// restore flows behind a Backend interface, so it is unit tested on any OS.
package startup

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Entry is one program that starts with Windows.
type Entry struct {
	Kind    string `json:"kind"`    // "Run" or "Folder"
	Scope   string `json:"scope"`   // "User" or "Machine"
	Name    string `json:"name"`    // value name or file name
	Command string `json:"command"` // what it runs
	Enabled bool   `json:"enabled"`
	Exists  bool   `json:"exists"` // does the program file exist
}

// Key is a stable id used in backups.
func (e Entry) Key() string { return e.Scope + "/" + e.Kind + "/" + e.Name }

// Backend reads the machine and changes the on/off state.
type Backend interface {
	List() ([]Entry, error)
	SetEnabled(e Entry, on bool) error
}

// Flags names the reasons an entry deserves a look.
func Flags(e Entry) []string {
	var f []string
	c := strings.ToLower(e.Command)
	if !e.Exists {
		f = append(f, "program missing")
	}
	for _, p := range []string{`\temp\`, `\downloads\`, `\appdata\local\temp`} {
		if strings.Contains(c, p) {
			f = append(f, "runs from a temp or downloads folder")
			break
		}
	}
	if strings.Contains(c, "powershell") && (strings.Contains(c, "-enc") || strings.Contains(c, "hidden")) {
		f = append(f, "hidden or encoded PowerShell")
	}
	if strings.Contains(c, "wscript") || strings.Contains(c, "mshta") {
		f = append(f, "script host")
	}
	return f
}

// ParseRegQuery reads the text of `reg query <key>`: lines of
// "    Name    REG_SZ    value".
func ParseRegQuery(out string) map[string]string {
	m := map[string]string{}
	for _, ln := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if !strings.HasPrefix(ln, "    ") {
			continue
		}
		t := strings.TrimSpace(ln)
		for _, ty := range []string{"REG_EXPAND_SZ", "REG_SZ", "REG_BINARY", "REG_DWORD"} {
			if i := strings.Index(t, "    "+ty); i > 0 {
				name := strings.TrimSpace(t[:i])
				val := strings.TrimSpace(t[i+4+len(ty):])
				m[name] = val
				break
			}
		}
	}
	return m
}

// ApprovedOn reads a StartupApproved hex value: first byte 02 or 06 means on,
// 03 means off. A missing value means on.
func ApprovedOn(hex string) bool {
	h := strings.ToLower(strings.TrimSpace(hex))
	if len(h) < 2 {
		return true
	}
	return h[0:2] != "03" && h[0:2] != "07"
}

// ProgramPath pulls the program file out of a command line.
func ProgramPath(cmd string) string {
	c := strings.TrimSpace(cmd)
	if strings.HasPrefix(c, `"`) {
		if i := strings.Index(c[1:], `"`); i >= 0 {
			return c[1 : 1+i]
		}
		return c[1:]
	}
	low := strings.ToLower(c)
	if i := strings.Index(low, ".exe"); i >= 0 {
		return c[:i+4]
	}
	if f := strings.Fields(c); len(f) > 0 {
		return f[0]
	}
	return c
}

// Options is the parsed command line.
type Options struct {
	Cmd     string // list, disable, enable, restore
	Target  string
	JSON    bool
	Backup  string
	Demo    bool
	Help    bool
	Version bool
	Self    bool
}

// Usage is the help text.
const Usage = `lumio-startupwise - see what starts with Windows, turn things off, and undo it

Usage:
  lumio-startupwise                    list startup programs with warnings
  lumio-startupwise boot               measured start-up slowdowns from the Windows event log
  lumio-startupwise disable <n|name>   turn one off (same switch Task Manager uses)
  lumio-startupwise enable <n|name>    turn it back on
  lumio-startupwise restore <file>     put everything back as in a backup file
  --backup <file>                  where disable saves the previous state (default lumio-startupwise-backup.json)
  --json                           machine-readable list
  --demo                           show a made-up list
  --selftest                       check the Windows access
  --version

Nothing is deleted: disabling flips the on/off flag, enabling flips it back.
Machine-wide entries need an administrator terminal.
`

// ParseArgs reads the command line.
func ParseArgs(a []string) (Options, error) {
	o := Options{Cmd: "list", Backup: "lumio-startupwise-backup.json"}
	var pos []string
	for i := 0; i < len(a); i++ {
		switch a[i] {
		case "-h", "--help":
			o.Help = true
		case "--version":
			o.Version = true
		case "--json":
			o.JSON = true
		case "--demo":
			o.Demo = true
		case "--selftest":
			o.Self = true
		case "--backup":
			if i+1 >= len(a) {
				return o, fmt.Errorf("--backup needs a file")
			}
			i++
			o.Backup = a[i]
		default:
			if strings.HasPrefix(a[i], "-") {
				return o, fmt.Errorf("unknown option %q", a[i])
			}
			pos = append(pos, a[i])
		}
	}
	if len(pos) > 0 {
		o.Cmd = pos[0]
		switch o.Cmd {
		case "list":
		case "boot":
		case "disable", "enable", "restore":
			if len(pos) != 2 {
				return o, fmt.Errorf("%s needs one argument", o.Cmd)
			}
			o.Target = pos[1]
		default:
			return o, fmt.Errorf("unknown command %q", o.Cmd)
		}
	}
	return o, nil
}

// Sort puts risky and enabled entries first.
func Sort(es []Entry) {
	sort.SliceStable(es, func(i, j int) bool {
		if es[i].Enabled != es[j].Enabled {
			return es[i].Enabled
		}
		if (len(Flags(es[i])) > 0) != (len(Flags(es[j])) > 0) {
			return len(Flags(es[i])) > 0
		}
		return strings.ToLower(es[i].Name) < strings.ToLower(es[j].Name)
	})
}

func state(e Entry) string {
	if e.Enabled {
		return "on"
	}
	return "off"
}

// Table renders the list.
func Table(es []Entry, items ...BootItem) string {
	var b strings.Builder
	w := 4
	for _, e := range es {
		if len(e.Name) > w {
			w = len(e.Name)
		}
	}
	if w > 28 {
		w = 28
	}
	fmt.Fprintf(&b, "%3s  %-3s  %-*s  %-7s  %s\n", "#", "ON", w, "NAME", "SCOPE", "COMMAND / WARNING")
	for i, e := range es {
		n := e.Name
		if len(n) > w {
			n = n[:w-3] + "..."
		}
		cmd := e.Command
		if len(cmd) > 70 {
			cmd = cmd[:67] + "..."
		}
		if it, ok := Match(e, items); ok && e.Enabled {
			cmd += fmt.Sprintf("   [Windows measured +%s at boot, %s]", secs(it.AvgDeg), boots(it.Count))
		}
		fmt.Fprintf(&b, "%3d  %-3s  %-*s  %-7s  %s\n", i+1, state(e), w, n, e.Scope, cmd)
		if f := Flags(e); len(f) > 0 {
			fmt.Fprintf(&b, "%3s  %-3s  %-*s  %-7s  ! %s\n", "", "", w, "", "", strings.Join(f, "; "))
		}
	}
	on := 0
	for _, e := range es {
		if e.Enabled {
			on++
		}
	}
	fmt.Fprintf(&b, "\n%d entries, %d start with Windows.\n", len(es), on)
	return b.String()
}

// Find picks an entry by 1-based number or by unique name part.
func Find(es []Entry, target string) (Entry, error) {
	var n int
	if _, err := fmt.Sscanf(target, "%d", &n); err == nil && fmt.Sprint(n) == target {
		if n < 1 || n > len(es) {
			return Entry{}, fmt.Errorf("no entry number %d", n)
		}
		return es[n-1], nil
	}
	var hits []Entry
	for _, e := range es {
		if strings.Contains(strings.ToLower(e.Name), strings.ToLower(target)) {
			hits = append(hits, e)
		}
	}
	switch len(hits) {
	case 0:
		return Entry{}, fmt.Errorf("nothing matches %q", target)
	case 1:
		return hits[0], nil
	}
	names := make([]string, len(hits))
	for i, h := range hits {
		names[i] = h.Name
	}
	return Entry{}, fmt.Errorf("%q matches %d entries (%s): use the number", target, len(hits), strings.Join(names, ", "))
}

// Backup is the file written before any change.
type Backup struct {
	Entries []Entry `json:"entries"`
}

// Run executes one command and returns the text to print and the exit code.
// writeFile and readFile are passed in so tests need no disk.
func Run(o Options, b Backend, writeFile func(string, []byte) error, readFile func(string) ([]byte, error)) (string, int) {
	es, err := b.List()
	if err != nil {
		return "lumio-startupwise: " + err.Error() + "\n", 2
	}
	Sort(es)
	switch o.Cmd {
	case "boot":
		bt, ok := b.(Booter)
		if !ok {
			return "lumio-startupwise: boot timing needs Windows\n", 2
		}
		raw, err := bt.BootEvents()
		if err != nil {
			return "lumio-startupwise: " + err.Error() + "\n", 2
		}
		items, err := ParseBootEvents(raw)
		if err != nil {
			return "lumio-startupwise: " + err.Error() + "\n", 2
		}
		if o.JSON {
			j, _ := json.MarshalIndent(items, "", "  ")
			return string(j) + "\n", 0
		}
		return BootTable(items, es), 0
	case "list":
		if o.JSON {
			j, _ := json.MarshalIndent(es, "", "  ")
			return string(j) + "\n", 0
		}
		var items []BootItem
		if bt, ok := b.(Booter); ok {
			if raw, err := bt.BootEvents(); err == nil {
				items, _ = ParseBootEvents(raw)
			}
		}
		return Table(es, items...), 0
	case "disable", "enable":
		e, err := Find(es, o.Target)
		if err != nil {
			return "lumio-startupwise: " + err.Error() + "\n", 2
		}
		on := o.Cmd == "enable"
		if e.Enabled == on {
			return fmt.Sprintf("%s is already %s.\n", e.Name, state(e)), 0
		}
		if !on {
			// keep the oldest saved state of each entry, so a second disable
			// never overwrites the way things were before the first one
			merged := append([]Entry(nil), es...)
			if raw, err := readOpt(readFile, o.Backup); err == nil && len(raw) > 0 {
				var old Backup
				if json.Unmarshal(raw, &old) == nil {
					first := map[string]Entry{}
					for _, oe := range old.Entries {
						first[oe.Key()] = oe
					}
					for i := range merged {
						if oe, ok := first[merged[i].Key()]; ok {
							merged[i].Enabled = oe.Enabled
						}
					}
				}
			}
			j, _ := json.MarshalIndent(Backup{Entries: merged}, "", "  ")
			if err := writeFile(o.Backup, j); err != nil {
				return "lumio-startupwise: could not write the backup, nothing changed: " + err.Error() + "\n", 2
			}
		}
		if err := b.SetEnabled(e, on); err != nil {
			return "lumio-startupwise: " + err.Error() + "\n", 2
		}
		msg := fmt.Sprintf("%s is now %s.\n", e.Name, state(Entry{Enabled: on}))
		if !on {
			msg += "Backup saved to " + o.Backup + ". Undo with: lumio-startupwise enable " + fmt.Sprintf("%q", e.Name) + "\nTakes effect at the next sign-in.\n"
		}
		return msg, 0
	case "restore":
		raw, err := readFile(o.Target)
		if err != nil {
			return "lumio-startupwise: " + err.Error() + "\n", 2
		}
		var bk Backup
		if err := json.Unmarshal(raw, &bk); err != nil {
			return "lumio-startupwise: not a backup file: " + err.Error() + "\n", 2
		}
		cur := map[string]Entry{}
		for _, e := range es {
			cur[e.Key()] = e
		}
		var out strings.Builder
		changed, bad := 0, 0
		for _, w := range bk.Entries {
			c, ok := cur[w.Key()]
			if !ok || c.Enabled == w.Enabled {
				continue
			}
			if err := b.SetEnabled(c, w.Enabled); err != nil {
				fmt.Fprintf(&out, "could not set %s: %v\n", w.Name, err)
				bad++
				continue
			}
			fmt.Fprintf(&out, "%s -> %s\n", w.Name, state(w))
			changed++
		}
		fmt.Fprintf(&out, "restored %d entries.\n", changed)
		if bad > 0 {
			return out.String(), 1
		}
		return out.String(), 0
	}
	return "", 2
}

func readOpt(f func(string) ([]byte, error), n string) ([]byte, error) {
	if f == nil {
		return nil, fmt.Errorf("no reader")
	}
	return f(n)
}
