package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
)

type detectedWindow struct {
	ID      uint64 `json:"id"`
	AppID   string `json:"app_id"`
	Title   string `json:"title"`
	Focused bool   `json:"is_focused"`
}

type applicationSnapshot struct {
	available bool
	windows   []detectedWindow
	focused   detectedWindow
}

// Niri streams a complete window snapshot first, followed by changes. Keep only
// the current windows in memory and ignore events unrelated to matching profiles.
func readNiriEvents(input io.Reader, update func(applicationSnapshot)) error {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 64*1024), 4<<20)
	windows := map[uint64]detectedWindow{}
	var focus uint64
	ready := false
	for scanner.Scan() {
		var event struct {
			WindowsChanged *struct {
				Windows []detectedWindow `json:"windows"`
			}
			WindowOpenedOrChanged *struct {
				Window detectedWindow `json:"window"`
			}
			WindowClosed *struct {
				ID uint64 `json:"id"`
			}
			WindowFocusChanged *struct {
				ID *uint64 `json:"id"`
			}
		}
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return err
		}
		switch {
		case event.WindowsChanged != nil:
			clear(windows)
			focus = 0
			ready = true
			for _, w := range event.WindowsChanged.Windows {
				windows[w.ID] = w
				if w.Focused {
					focus = w.ID
				}
			}
		case event.WindowOpenedOrChanged != nil:
			w := event.WindowOpenedOrChanged.Window
			windows[w.ID] = w
			if w.Focused {
				focus = w.ID
			} else if focus == w.ID {
				focus = 0
			}
		case event.WindowClosed != nil:
			delete(windows, event.WindowClosed.ID)
			if focus == event.WindowClosed.ID {
				focus = 0
			}
		case event.WindowFocusChanged != nil:
			focus = 0
			if event.WindowFocusChanged.ID != nil {
				focus = *event.WindowFocusChanged.ID
			}
		default:
			continue
		}
		if !ready {
			continue
		}
		snapshot := applicationSnapshot{available: true, focused: windows[focus]}
		for _, w := range windows {
			snapshot.windows = append(snapshot.windows, w)
		}
		slices.SortFunc(snapshot.windows, func(a, b detectedWindow) int {
			if a.ID < b.ID {
				return -1
			}
			if a.ID > b.ID {
				return 1
			}
			return 0
		})
		update(snapshot)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return io.EOF
}

func watchApplications(ctx context.Context, update func(applicationSnapshot)) {
	if os.Getenv("NIRI_SOCKET") == "" {
		update(applicationSnapshot{})
		return
	}
	for ctx.Err() == nil {
		cmd := exec.CommandContext(ctx, "niri", "msg", "--json", "event-stream")
		cmd.Stderr = io.Discard
		if stdout, err := cmd.StdoutPipe(); err == nil {
			if err = cmd.Start(); err == nil {
				_ = readNiriEvents(stdout, update)
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
			}
		}
		if ctx.Err() != nil {
			return
		}
		update(applicationSnapshot{})
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}

type desktopApplication struct{ name, id, windowClass string }
type applicationChoice struct {
	name, id, status string
	detected         bool
}

func readDesktopApplications() []desktopApplication {
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		if home, err := os.UserHomeDir(); err == nil {
			dataHome = filepath.Join(home, ".local", "share")
		}
	}
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	roots := append([]string{dataHome}, filepath.SplitList(dirs)...)
	var apps []desktopApplication
	seen := map[string]bool{}
	for _, root := range roots {
		if root == "" {
			continue
		}
		base := filepath.Join(root, "applications")
		_ = filepath.WalkDir(base, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".desktop") {
				return nil
			}
			relative, err := filepath.Rel(base, path)
			if err != nil {
				return nil
			}
			id := strings.TrimSuffix(strings.ReplaceAll(relative, string(filepath.Separator), "-"), ".desktop")
			if seen[id] {
				return nil
			}
			seen[id] = true
			file, err := os.Open(path)
			if err != nil {
				return nil
			}
			defer file.Close()
			values := map[string]string{}
			section := false
			scan := bufio.NewScanner(io.LimitReader(file, 128<<10))
			for scan.Scan() {
				line := strings.TrimSpace(scan.Text())
				if strings.HasPrefix(line, "[") {
					if section {
						break
					}
					section = line == "[Desktop Entry]"
					continue
				}
				if section {
					if key, value, ok := strings.Cut(line, "="); ok {
						values[key] = value
					}
				}
			}
			if values["Type"] == "Application" && values["Name"] != "" && values["Hidden"] != "true" && values["NoDisplay"] != "true" {
				apps = append(apps, desktopApplication{values["Name"], id, values["StartupWMClass"]})
			}
			return nil
		})
	}
	return apps
}

func normalizedAppID(id string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(id)), ".exe")
}

func applicationChoices(installed []desktopApplication, snapshot applicationSnapshot) []applicationChoice {
	running := map[string]detectedWindow{}
	unidentified := false
	for _, w := range snapshot.windows {
		if w.AppID == "" {
			unidentified = true
			continue
		}
		running[normalizedAppID(w.AppID)] = w
	}
	var result []applicationChoice
	seen := map[string]bool{}
	for _, app := range installed {
		window, ok := running[normalizedAppID(app.id)]
		if !ok && app.windowClass != "" {
			window, ok = running[normalizedAppID(app.windowClass)]
		}
		id, status := app.id, "Instalada · ID por confirmar"
		if !snapshot.available {
			status = "Instalada · detección no disponible"
		}
		if ok {
			id, status = window.AppID, "En ejecución · detección disponible"
		}
		if seen[normalizedAppID(id)] {
			continue
		}
		seen[normalizedAppID(id)] = true
		result = append(result, applicationChoice{app.name, id, status, ok})
	}
	for id, w := range running {
		if !seen[id] {
			result = append(result, applicationChoice{w.AppID, w.AppID, "En ejecución · detección disponible", true})
		}
	}
	if unidentified {
		result = append(result, applicationChoice{"Ventana sin identificador", "", "Detección no disponible", false})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].detected != result[j].detected {
			return result[i].detected
		}
		return strings.ToLower(result[i].name) < strings.ToLower(result[j].name)
	})
	return result
}
