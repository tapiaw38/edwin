package apps

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/tapiaw38/edwin/internal/config"
	"github.com/tapiaw38/edwin/internal/history"
	"github.com/tapiaw38/edwin/internal/platform/commands"
)

type App struct {
	Name     string
	Exec     string
	ExecArgs []string
	Icon     string
}

const quickSearchResultLimit = 6

func Load() []App {
	return loadFromDirs(applicationDirs())
}

func loadFromDirs(dirs []string) []App {
	var apps []App
	seenIDs := make(map[string]struct{})

	for _, dir := range dirs {
		_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".desktop") {
				return nil
			}
			relative, err := filepath.Rel(dir, path)
			if err != nil {
				return nil
			}
			id := strings.ReplaceAll(filepath.ToSlash(relative), "/", "-")
			if _, exists := seenIDs[id]; exists {
				return nil
			}
			seenIDs[id] = struct{}{}
			if app, ok := parseDesktop(path); ok {
				apps = append(apps, app)
			}
			return nil
		})
	}
	return apps
}

func applicationDirs() []string {
	seen := make(map[string]bool)
	var dirs []string

	add := func(dir string) {
		if dir == "" || seen[dir] {
			return
		}
		seen[dir] = true
		dirs = append(dirs, dir)
	}

	add(config.DataHomeFile("applications"))
	for _, dataDir := range strings.Split(os.Getenv("XDG_DATA_DIRS"), ":") {
		if dataDir == "" {
			continue
		}
		add(filepath.Join(dataDir, "applications"))
	}
	add("/usr/local/share/applications")
	add("/usr/share/applications")

	return dirs
}

func parseDesktop(path string) (App, bool) {
	f, err := os.Open(path)
	if err != nil {
		return App{}, false
	}
	defer f.Close()

	var app App
	inDesktopEntry := false
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "[Desktop Entry]" {
			inDesktopEntry = true
			continue
		}
		if strings.HasPrefix(line, "[") {
			inDesktopEntry = false
			continue
		}
		if !inDesktopEntry {
			continue
		}

		if strings.HasPrefix(line, "Name=") && app.Name == "" {
			app.Name = strings.TrimPrefix(line, "Name=")
		} else if strings.HasPrefix(line, "Exec=") {
			app.ExecArgs = parseDesktopExec(strings.TrimPrefix(line, "Exec="))
			app.Exec = strings.Join(app.ExecArgs, " ")
		} else if strings.HasPrefix(line, "Icon=") {
			app.Icon = strings.TrimPrefix(line, "Icon=")
		} else if strings.HasPrefix(line, "NoDisplay=true") {
			return App{}, false
		}
	}

	if app.Name == "" || app.Exec == "" {
		return App{}, false
	}
	return app, true
}

func cleanDesktopExec(execCmd string) string {
	return strings.Join(parseDesktopExec(execCmd), " ")
}

func parseDesktopExec(command string) []string {
	var args []string
	var current strings.Builder
	quoted := rune(0)
	escaped := false
	flush := func() {
		if current.Len() > 0 {
			args = append(args, current.String())
			current.Reset()
		}
	}
	for _, r := range command {
		if escaped {
			current.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' && quoted != '\'' {
			escaped = true
			continue
		}
		if quoted != 0 {
			if r == quoted {
				quoted = 0
			} else {
				current.WriteRune(r)
			}
			continue
		}
		if r == '\'' || r == '"' {
			quoted = r
		} else if r == ' ' || r == '\t' {
			flush()
		} else {
			current.WriteRune(r)
		}
	}
	if escaped {
		current.WriteByte('\\')
	}
	flush()
	clean := args[:0]
	for _, arg := range args {
		if strings.HasPrefix(arg, "%") || strings.HasPrefix(arg, "@@") {
			continue
		}
		clean = append(clean, arg)
	}
	return clean
}

type scoredApp struct {
	app   App
	score int
}

func sortByScoreDescending(results []scoredApp) {
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].score > results[i].score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}
}

func toApps(results []scoredApp) []App {
	out := make([]App, len(results))
	for i, r := range results {
		out[i] = r.app
	}
	return out
}

func QuickSearch(apps []App, query string) []App {
	if query == "" {
		return nil
	}
	query = strings.ToLower(query)

	var results []scoredApp
	for _, app := range apps {
		name := strings.ToLower(app.Name)
		switch {
		case strings.HasPrefix(name, query):
			results = append(results, scoredApp{app, 100 + history.Score(app.Name)*3})
		case strings.Contains(name, " "+query):
			results = append(results, scoredApp{app, 50 + history.Score(app.Name)*3})
		}
	}

	sortByScoreDescending(results)
	if len(results) > quickSearchResultLimit {
		results = results[:quickSearchResultLimit]
	}
	return toApps(results)
}

func Search(apps []App, query string) []App {
	if query == "" {
		return apps
	}
	query = strings.ToLower(query)

	var results []scoredApp
	for _, app := range apps {
		if score := fuzzyScore(strings.ToLower(app.Name), query); score > 0 {
			score += history.Score(app.Name) * 3
			results = append(results, scoredApp{app, score})
		}
	}

	sortByScoreDescending(results)
	return toApps(results)
}

const (
	fuzzyScoreCharMatch       = 1
	fuzzyScoreStartOfString   = 5
	fuzzyScoreAfterSeparator  = 3
	fuzzyScoreConsecutiveStep = 2
)

func isWordSeparator(b byte) bool {
	return b == ' ' || b == '-' || b == '_'
}

func fuzzyScore(name, query string) int {
	if len(query) == 0 {
		return 1
	}
	if len(name) == 0 {
		return 0
	}

	score := 0
	qi := 0
	consecutive := 0
	prevMatch := -2

	for ni := 0; ni < len(name) && qi < len(query); ni++ {
		if name[ni] != query[qi] {
			continue
		}
		score += fuzzyScoreCharMatch
		if ni == 0 {
			score += fuzzyScoreStartOfString
		}
		if ni > 0 && isWordSeparator(name[ni-1]) {
			score += fuzzyScoreAfterSeparator
		}
		if ni == prevMatch+1 {
			consecutive++
			score += consecutive * fuzzyScoreConsecutiveStep
		} else {
			consecutive = 0
		}
		prevMatch = ni
		qi++
	}

	if qi < len(query) {
		return 0
	}
	return score
}

func Launch(app App) error {
	parts := app.ExecArgs
	if len(parts) == 0 {
		parts = parseDesktopExec(app.Exec)
	}
	if len(parts) == 0 {
		return os.ErrInvalid
	}
	cmd := commands.Command(parts[0], parts[1:]...)
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		_ = cmd.Wait()
	}()
	return nil
}
