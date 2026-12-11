// Package main provides the CLI entrypoint for MooFetch.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/sebasinmas/MooFetch/internal/domain"
	"github.com/sebasinmas/MooFetch/internal/kernel"
	"github.com/sebasinmas/MooFetch/internal/logger"
	"github.com/sebasinmas/MooFetch/internal/plugins/demo"
	"github.com/sebasinmas/MooFetch/internal/plugins/moodle"
	"github.com/sebasinmas/MooFetch/internal/tui"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := realMain(ctx, os.Stderr)
	stop()
	os.Exit(code)
}

// realMain executes the CLI and returns the POSIX exit code, reporting
// errors on stderr. Split from main so it can be tested without os.Exit.
func realMain(ctx context.Context, stderr io.Writer) int {
	err := Execute(ctx)
	if err == nil {
		return ExitSuccess
	}
	if !errors.Is(err, context.Canceled) && !errors.Is(err, tui.ErrFormAborted) {
		_, _ = fmt.Fprintf(stderr, "Error: %v\n", err)
	}
	return DetermineExitCode(ctx, err)
}

func setupLogger(logPath string, concurrency int, outputDir string, form *tui.FormData, isDemo bool) (*logger.Logger, string) {
	if logPath == "" {
		return nil, ""
	}

	l, err := logger.New(logPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Advertencia: no se pudo inicializar el registro de depuración: %v\n", err)
		return nil, ""
	}

	if isDemo {
		l.Printf("MooFetch inicializado en MODO DEMO. Concurrencia: %d | Directorio: %s", concurrency, outputDir)
	} else {
		l.Printf("MooFetch inicializado. Concurrencia: %d | Directorio: %s", concurrency, outputDir)
	}
	l.Printf("Cookie de sesión: %s", logger.RedactCookie(form.Cookie))
	l.Printf("Total de URLs en cola: %d", len(form.URLs))
	return l, logPath
}

// createTasks builds one task per file. On the API route (form.Items) each
// task carries the token in Task.Token, never in the URL, and is saved in its
// own sub-folder; the sub-folder is checked to stay inside outputDir.
func createTasks(form *tui.FormData, outputDir string) ([]domain.Task, error) {
	if len(form.Items) == 0 {
		tasks := make([]domain.Task, len(form.URLs))
		for i, u := range form.URLs {
			tasks[i] = domain.Task{
				ID:        i + 1,
				URL:       u,
				Cookie:    form.Cookie,
				OutputDir: outputDir,
			}
		}
		return tasks, nil
	}
	tasks := make([]domain.Task, len(form.Items))
	targets := make([]target, len(form.Items))
	for i, it := range form.Items {
		// The name the plugin derives from the URL, so that what is compared
		// below is what ends up on disk.
		name := moodle.SanitizeFilename(moodle.ExtractFilename(it.URL, nil, i+1))
		sub, name := fitPath(pathGOOS, outputDir, it.SubDir, name)
		dir, err := safeOutputDir(outputDir, sub)
		if err != nil {
			return nil, err
		}
		targets[i] = target{dir: dir, name: moodle.SanitizeFilename(name), room: fileRoom(pathGOOS, outputDir, sub)}
		tasks[i] = domain.Task{
			ID:        i + 1,
			URL:       it.URL,
			Cookie:    form.Cookie,
			Token:     form.Token,
			TokenHost: tokenHostFor(form),
			OutputDir: dir,
		}
	}
	// Always set the name: a different one in the server's response would
	// escape the comparison between tasks.
	for i, name := range uniqueNames(targets) {
		tasks[i].FileName = name
	}
	return tasks, nil
}

// target is where one file wants to be saved. room is the longest name, in
// characters, that fits there (0 = no limit).
type target struct {
	dir, name string
	room      int
}

func (t target) key(name string) string { return strings.ToLower(filepath.Join(t.dir, name)) }

// uniqueNames gives every target a name of its own inside its folder, ignoring
// case, so two files never overwrite each other. The first file with a name
// keeps it; the others get " (2)", " (3)"..., skipping names that are real.
func uniqueNames(targets []target) []string {
	names := make([]string, len(targets))
	taken := make(map[string]bool, len(targets))
	var repeated []int
	for i, t := range targets {
		if k := t.key(t.name); !taken[k] {
			taken[k], names[i] = true, t.name
		} else {
			repeated = append(repeated, i)
		}
	}
	next := map[string]int{} // folder + wanted name -> next number to try
	for _, i := range repeated {
		t := targets[i]
		wanted := t.key(t.name)
		n := max(next[wanted], 2)
		name := numbered(t.name, n, t.room)
		for taken[t.key(name)] {
			n++
			name = numbered(t.name, n, t.room)
		}
		next[wanted] = n + 1
		taken[t.key(name)], names[i] = true, name
	}
	return names
}

// numbered is "name (n).ext", with the stem cut as needed so that the number
// survives both the plugin's length cap and the room left in the path.
func numbered(name string, n, room int) string {
	ext := filepath.Ext(name)
	if len(ext) > maxKeptExt {
		ext = ""
	}
	base := strings.TrimSuffix(name, ext)
	tag := fmt.Sprintf(" (%d)", n)
	for {
		c := base + tag + ext
		fits := moodle.SanitizeFilename(c) == c && (room <= 0 || utf8.RuneCountInString(c) <= room)
		if fits || utf8.RuneCountInString(base) <= 1 {
			return c
		}
		base = trimEnds(cutRunes(base, utf8.RuneCountInString(base)-1))
	}
}

// tokenHostFor is the only host a web-service token may be sent to: the campus
// the user logged in to. Without a token there is nothing to pin.
func tokenHostFor(form *tui.FormData) string {
	if form.Token == "" {
		return ""
	}
	return strings.ToLower(form.Campus)
}

// safeOutputDir joins outputDir and subDir, refusing any result that is not
// inside outputDir (defense in depth: the wizard already sanitizes names).
func safeOutputDir(outputDir, subDir string) (string, error) {
	dir := filepath.Join(outputDir, filepath.FromSlash(subDir))
	rel, err := filepath.Rel(outputDir, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("la subcarpeta %q queda fuera de la carpeta de salida", subDir)
	}
	return dir, nil
}

func initKernel(concurrency int, l *logger.Logger, isDemo bool) *kernel.Kernel {
	opts := []kernel.Option{
		kernel.WithConcurrency(concurrency),
	}
	if isDemo {
		opts = append(opts,
			kernel.WithPlugins([]kernel.DownloaderPlugin{
				demo.New(demo.WithLogger(l)),
			}),
		)
	} else {
		opts = append(opts,
			kernel.WithPlugins([]kernel.DownloaderPlugin{
				moodle.New(moodle.WithLogger(l)),
			}),
		)
	}
	if l != nil {
		opts = append(opts, kernel.WithLogger(l))
	}
	return kernel.New(opts...)
}

func handleCompletion(results []domain.Result, logPath string) error {
	var failedResults []domain.Result
	for _, res := range results {
		if res.Err != nil {
			failedResults = append(failedResults, res)
		}
	}

	if logPath != "" {
		fmt.Printf("\n📄 Registro de depuración guardado en: %s\n", logPath)
	}

	if len(failedResults) > 0 {
		return &BatchError{Results: failedResults}
	}
	return nil
}
