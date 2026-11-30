package startup

type demoBackend struct{ es []Entry }

func (d *demoBackend) BootEvents() (string, error) { return demoEvents, nil }

const demoEvents = `<Event><System><TimeCreated SystemTime="2026-11-24T07:10:00Z"/></System><EventData><Data Name="Name">OneDrive.exe</Data><Data Name="TotalTime">11200</Data><Data Name="DegradationTime">9400</Data></EventData></Event>
<Event><System><TimeCreated SystemTime="2026-11-27T07:02:00Z"/></System><EventData><Data Name="Name">OneDrive.exe</Data><Data Name="TotalTime">8600</Data><Data Name="DegradationTime">6900</Data></EventData></Event>
<Event><System><TimeCreated SystemTime="2026-11-27T07:02:00Z"/></System><EventData><Data Name="Name">Update.exe</Data><Data Name="TotalTime">5100</Data><Data Name="DegradationTime">3900</Data></EventData></Event>
<Event><System><TimeCreated SystemTime="2026-11-26T07:04:00Z"/></System><EventData><Data Name="Name">steam.exe</Data><Data Name="TotalTime">2600</Data><Data Name="DegradationTime">1200</Data></EventData></Event>`

func (d *demoBackend) List() ([]Entry, error) { return append([]Entry(nil), d.es...), nil }
func (d *demoBackend) SetEnabled(e Entry, on bool) error {
	for i := range d.es {
		if d.es[i].Key() == e.Key() {
			d.es[i].Enabled = on
		}
	}
	return nil
}

// Demo runs the real flows on a made-up list and returns the text.
func Demo() string {
	b := &demoBackend{es: []Entry{
		{Kind: "Run", Scope: "User", Name: "OneDrive", Command: `"C:\Program Files\Microsoft OneDrive\OneDrive.exe" /background`, Enabled: true, Exists: true},
		{Kind: "Run", Scope: "User", Name: "Discord", Command: `C:\Users\you\AppData\Local\Discord\Update.exe --processStart Discord.exe`, Enabled: true, Exists: true},
		{Kind: "Run", Scope: "User", Name: "SteamClient", Command: `"C:\Program Files (x86)\Steam\steam.exe" -silent`, Enabled: true, Exists: true},
		{Kind: "Run", Scope: "User", Name: "OldUpdater", Command: `C:\Users\you\AppData\Local\Temp\upd3.exe /s`, Enabled: true, Exists: false},
		{Kind: "Run", Scope: "Machine", Name: "SecurityHealth", Command: `%windir%\system32\SecurityHealthSystray.exe`, Enabled: true, Exists: true},
		{Kind: "Folder", Scope: "User", Name: "Notes.lnk", Command: `C:\Users\you\AppData\Roaming\Microsoft\Windows\Start Menu\Programs\Startup\Notes.lnk`, Enabled: false, Exists: true},
	}}
	files := map[string][]byte{}
	w := func(n string, d []byte) error { files[n] = d; return nil }
	r := func(n string) ([]byte, error) { return files[n], nil }
	s := "lumio-startupwise (SIMULATED data: made-up programs and timings, real code)\n\n$ lumio-startupwise\n"
	out, _ := Run(Options{Cmd: "list", Backup: "b.json"}, b, w, r)
	s += out + "\n$ lumio-startupwise boot\n"
	out, _ = Run(Options{Cmd: "boot"}, b, w, r)
	s += out + "\n$ lumio-startupwise disable OldUpdater\n"
	out, _ = Run(Options{Cmd: "disable", Target: "OldUpdater", Backup: "lumio-startupwise-backup.json"}, b, w, r)
	s += out + "\n$ lumio-startupwise disable Discord\n"
	out, _ = Run(Options{Cmd: "disable", Target: "Discord", Backup: "lumio-startupwise-backup.json"}, b, w, r)
	s += out
	return s
}
