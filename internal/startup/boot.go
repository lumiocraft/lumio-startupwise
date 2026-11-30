package startup

import (
	"encoding/xml"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// BootItem is what Windows measured for one program, driver or service that
// slowed down start-up (Diagnostics-Performance event 101).
type BootItem struct {
	Name     string    `json:"name"`     // file name, e.g. OneDrive.exe
	Friendly string    `json:"friendly"` // friendly name when the vendor gave one
	Path     string    `json:"path"`
	Count    int       `json:"count"`     // how many slow boots it showed up in
	AvgTotal int       `json:"avg_total"` // ms, average total start time
	MaxTotal int       `json:"max_total"` // ms
	AvgDeg   int       `json:"avg_degradation"`
	Last     time.Time `json:"last"`
}

type evXML struct {
	Events []struct {
		System struct {
			Time struct {
				At string `xml:"SystemTime,attr"`
			} `xml:"TimeCreated"`
		} `xml:"System"`
		Data []struct {
			Name  string `xml:"Name,attr"`
			Value string `xml:",chardata"`
		} `xml:"EventData>Data"`
	} `xml:"Event"`
}

// ParseBootEvents reads the XML that `wevtutil qe ... /f:xml` prints (a run of
// <Event> elements without a root) and groups the 101 events by file name.
func ParseBootEvents(raw string) ([]BootItem, error) {
	var x evXML
	if err := xml.Unmarshal([]byte("<Events>"+stripDecl(raw)+"</Events>"), &x); err != nil {
		return nil, fmt.Errorf("could not read the event log XML: %w", err)
	}
	type acc struct {
		BootItem
		sumTotal, sumDeg int
	}
	m := map[string]*acc{}
	for _, e := range x.Events {
		f := map[string]string{}
		for _, d := range e.Data {
			f[d.Name] = strings.TrimSpace(d.Value)
		}
		name := f["Name"]
		if name == "" {
			continue
		}
		total, _ := strconv.Atoi(f["TotalTime"])
		deg, _ := strconv.Atoi(f["DegradationTime"])
		key := strings.ToLower(name)
		a := m[key]
		if a == nil {
			a = &acc{BootItem: BootItem{Name: name, Friendly: f["FriendlyName"], Path: f["Path"]}}
			m[key] = a
		}
		a.Count++
		a.sumTotal += total
		a.sumDeg += deg
		if total > a.MaxTotal {
			a.MaxTotal = total
		}
		if t, err := time.Parse(time.RFC3339Nano, e.System.Time.At); err == nil && t.After(a.Last) {
			a.Last = t
		}
	}
	var out []BootItem
	for _, a := range m {
		a.AvgTotal = a.sumTotal / a.Count
		a.AvgDeg = a.sumDeg / a.Count
		out = append(out, a.BootItem)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].AvgDeg != out[j].AvgDeg {
			return out[i].AvgDeg > out[j].AvgDeg
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

func stripDecl(s string) string {
	for {
		i := strings.Index(s, "<?xml")
		if i < 0 {
			return s
		}
		j := strings.Index(s[i:], "?>")
		if j < 0 {
			return s
		}
		s = s[:i] + s[i+j+2:]
	}
}

// Booter is implemented by backends that can return the raw event XML.
type Booter interface {
	BootEvents() (string, error)
}

func boots(n int) string {
	if n == 1 {
		return "1 boot"
	}
	return fmt.Sprintf("%d boots", n)
}

func secs(ms int) string { return fmt.Sprintf("%.1fs", float64(ms)/1000) }

func baseName(cmd string) string {
	p := ProgramPath(cmd)
	if i := strings.LastIndexAny(p, `\/`); i >= 0 {
		p = p[i+1:]
	}
	return strings.ToLower(p)
}

// Match finds the measured item for a startup entry by program file name.
func Match(e Entry, items []BootItem) (BootItem, bool) {
	b := baseName(e.Command)
	for _, it := range items {
		if strings.ToLower(it.Name) == b {
			return it, true
		}
	}
	return BootItem{}, false
}

// BootTable renders the measured slowdowns. Items that are also startup
// entries get their list number, so you can run `disable <n>`.
func BootTable(items []BootItem, es []Entry) string {
	if len(items) == 0 {
		return "Windows has not logged any slow start-up item (event 101) on this PC.\nThat is good news, or the log was cleared. Boot timing only exists for items that were slow.\n"
	}
	num := map[string]int{}
	for i, e := range es {
		num[baseName(e.Command)] = i + 1
	}
	var b strings.Builder
	w := 4
	for _, it := range items {
		if len(it.Name) > w {
			w = len(it.Name)
		}
	}
	if w > 30 {
		w = 30
	}
	fmt.Fprintf(&b, "%-*s  %6s  %9s  %8s  %5s  %-10s  %s\n", w, "ITEM", "SLOWER", "TOTAL AVG", "TOTAL MAX", "BOOTS", "LAST", "IN STARTUP LIST")
	for _, it := range items {
		n := it.Name
		if len(n) > w {
			n = n[:w-3] + "..."
		}
		in := "-"
		if k, ok := num[strings.ToLower(it.Name)]; ok {
			in = fmt.Sprintf("yes, #%d", k)
		}
		last := "-"
		if !it.Last.IsZero() {
			last = it.Last.Format("2006-01-02")
		}
		fmt.Fprintf(&b, "%-*s  %6s  %9s  %8s  %5d  %-10s  %s\n", w, n, secs(it.AvgDeg), secs(it.AvgTotal), secs(it.MaxTotal), it.Count, last, in)
	}
	b.WriteString("\nSLOWER is the average time the item added to start-up when Windows flagged it, as logged by Windows itself.\nWindows only logs items that were slow, so an item that is missing here was not flagged.\n")
	return b.String()
}
