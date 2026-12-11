package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/sebasinmas/MooFetch/internal/domain"
	"github.com/sebasinmas/MooFetch/internal/plugins/moodle"
	"github.com/sebasinmas/MooFetch/internal/tui"
)

func fullLen(out, sub, file string) int {
	return utf8.RuneCountInString(out) + 1 + utf8.RuneCountInString(strings.ReplaceAll(sub, "/", "\\")) +
		utf8.RuneCountInString(file) + len(partSuffix)
}

func TestFitPath_NotWindowsIsUntouched(t *testing.T) {
	long := strings.Repeat("a", 90) + "/" + strings.Repeat("b", 90) + "/" + strings.Repeat("c", 90) + "/"
	for _, goos := range []string{"linux", "darwin"} {
		sub, name := fitPath(goos, "/out", long, strings.Repeat("n", 100)+".pdf")
		if sub != long || len(name) != 104 {
			t.Errorf("%s: path must not change", goos)
		}
	}
}

func TestFitPath_WindowsKeepsShortPaths(t *testing.T) {
	sub, name := fitPath("windows", `C:\Users\ana\Descargas`, "Cálculo/01 - Límites/", "Guía 1.pdf")
	if sub != "Cálculo/01 - Límites/" || name != "Guía 1.pdf" {
		t.Errorf("got %q %q", sub, name)
	}
}

func TestFitPath_WindowsShrinksLongPaths(t *testing.T) {
	out := `C:\Users\ana\Descargas\MooFetch`
	tests := []struct {
		name string
		sub  string
		file string
	}{
		{"deep nesting", strings.Join([]string{strings.Repeat("Curso ", 15), "03 - " + strings.Repeat("Unidad ", 12), strings.Repeat("Carpeta ", 10), strings.Repeat("Sub ", 20), strings.Repeat("Otra ", 20)}, "/") + "/", "Guía de ejercicios.pdf"},
		{"huge file name", "Curso/01 - Intro/", strings.Repeat("nombre muy largo ", 20) + ".pdf"},
		{"both", strings.Repeat("x", 100) + "/" + strings.Repeat("y", 100) + "/" + strings.Repeat("z", 100) + "/", strings.Repeat("f", 120) + ".pptx"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sub, name := fitPath("windows", out, tc.sub, tc.file)
			if got := fullLen(out, sub, name); got > windowsPathBudget {
				t.Errorf("path is %d characters, budget %d (%q, %q)", got, windowsPathBudget, sub, name)
			}
			if filepath.Ext(name) != filepath.Ext(tc.file) {
				t.Errorf("extension lost: %q", name)
			}
			if strings.HasPrefix(sub, "/") || strings.Contains(sub, "..") || strings.Contains(sub, "//") {
				t.Errorf("bad sub dir %q", sub)
			}
			for _, seg := range splitSegments(sub) {
				if strings.HasSuffix(seg, ".") || strings.HasSuffix(seg, " ") || seg == "" {
					t.Errorf("segment %q is not valid on Windows", seg)
				}
			}
		})
	}
}

func TestFitPath_KeepsNumberedPrefix(t *testing.T) {
	sub, _ := fitPath("windows", `C:\out`, strings.Repeat("Curso ", 30)+"/03 - "+strings.Repeat("Sección ", 25)+"/", "a.pdf")
	segs := splitSegments(sub)
	if len(segs) != 2 || !strings.HasPrefix(segs[1], "03 - ") {
		t.Errorf("the section number must survive shortening: %q", segs)
	}
}

func TestCreateTasks_SameNameInSameFolderGetsSuffix(t *testing.T) {
	out := t.TempDir()
	form := &tui.FormData{
		Token:  testToken,
		Campus: "c.cl",
		Items: []tui.Download{
			{URL: "https://c.cl/webservice/pluginfile.php/1/mod_resource/content/1/Clase.pdf", SubDir: "Curso/01 - A/"},
			{URL: "https://c.cl/webservice/pluginfile.php/2/mod_resource/content/1/Clase.pdf", SubDir: "Curso/01 - A/"},
			{URL: "https://c.cl/webservice/pluginfile.php/3/mod_resource/content/1/clase.PDF", SubDir: "Curso/01 - A/"},
			{URL: "https://c.cl/webservice/pluginfile.php/4/mod_resource/content/1/Clase.pdf", SubDir: "Curso/02 - B/"},
		},
	}
	tasks, err := createTasks(form, out)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Clase.pdf", "Clase (2).pdf", "clase (3).PDF", "Clase.pdf"}
	for i, task := range tasks {
		if task.FileName != want[i] {
			t.Errorf("task %d FileName = %q, want %q", i, task.FileName, want[i])
		}
	}
}

func TestCreateTasks_WindowsShortensLongNestedFolders(t *testing.T) {
	old := pathGOOS
	pathGOOS = "windows"
	t.Cleanup(func() { pathGOOS = old })
	out := t.TempDir()
	deep := "Curso " + strings.Repeat("largo ", 15) + "/03 - " + strings.Repeat("Unidad ", 12) + "/" + strings.Repeat("Carpeta ", 10) + "/" + strings.Repeat("Sub ", 20) + "/"
	form := &tui.FormData{Token: testToken, Campus: "c.cl", Items: []tui.Download{
		{URL: "https://c.cl/webservice/pluginfile.php/1/mod_folder/content/0/Guia.pdf", SubDir: deep},
	}}
	tasks, err := createTasks(form, out)
	if err != nil {
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(out)
	rel, _ := filepath.Rel(abs, tasks[0].OutputDir)
	if n := fullLen(abs, filepath.ToSlash(rel)+"/", "Guia.pdf"); n > windowsPathBudget {
		t.Errorf("task path has %d characters", n)
	}
}

// writtenPaths is where each task ends up on disk, as the plugin computes it.
func writtenPaths(tasks []domain.Task) []string {
	out := make([]string, len(tasks))
	for i, task := range tasks {
		name := moodle.ExtractFilename(task.URL, nil, task.ID)
		if task.FileName != "" {
			name = moodle.SanitizeFilename(task.FileName)
		}
		out[i] = strings.ToLower(filepath.Join(task.OutputDir, name))
	}
	return out
}

func TestCreateTasks_NeverTwoTasksOnTheSameFile(t *testing.T) {
	long := strings.Repeat("a", 200)
	tests := map[string][]string{
		"generated suffix meets a real name": {"Guia.pdf", "Guia.pdf", "Guia (2).pdf"},
		"real name listed first":             {"Guia (2).pdf", "Guia.pdf", "Guia.pdf"},
		"invalid characters become equal":    {"x%3F.pdf", "x%2A.pdf"},
		"leading space is stripped":          {"Guia.pdf", "%20Guia.pdf"},
		"long names differ past the cap":     {long + "1.pdf", long + "2.pdf"},
		"long repeated name":                 {long + ".pdf", long + ".pdf", long + ".pdf"},
	}
	for name, files := range tests {
		for _, goos := range []string{"linux", "windows"} {
			t.Run(goos+"/"+name, func(t *testing.T) {
				old := pathGOOS
				pathGOOS = goos
				t.Cleanup(func() { pathGOOS = old })
				form := &tui.FormData{Token: testToken, Campus: "c.cl"}
				for i, f := range files {
					form.Items = append(form.Items, tui.Download{
						URL:    fmt.Sprintf("https://c.cl/webservice/pluginfile.php/%d/mod_resource/content/1/%s", i, f),
						SubDir: "Curso/01 - A/",
					})
				}
				tasks, err := createTasks(form, t.TempDir())
				if err != nil {
					t.Fatal(err)
				}
				seen := map[string]int{}
				for i, p := range writtenPaths(tasks) {
					if j, dup := seen[p]; dup {
						t.Errorf("tasks %d and %d write the same file %q", j, i, filepath.Base(p))
					}
					seen[p] = i
					if n := moodle.SanitizeFilename(tasks[i].FileName); tasks[i].FileName == "" || n != tasks[i].FileName {
						t.Errorf("task %d: FileName %q is not the name written (%q)", i, tasks[i].FileName, n)
					}
					if filepath.Ext(p) != ".pdf" {
						t.Errorf("extension lost: %q", p)
					}
				}
			})
		}
	}
}

func TestCreateTasks_RealNamesKeepTheirName(t *testing.T) {
	form := &tui.FormData{Token: testToken, Campus: "c.cl"}
	for i, f := range []string{"Guia.pdf", "Guia.pdf", "Guia%20%282%29.pdf"} {
		form.Items = append(form.Items, tui.Download{URL: fmt.Sprintf("https://c.cl/webservice/pluginfile.php/%d/%s", i, f)})
	}
	tasks, err := createTasks(form, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"Guia.pdf", "Guia (3).pdf", "Guia (2).pdf"} {
		if tasks[i].FileName != want {
			t.Errorf("task %d FileName = %q, want %q", i, tasks[i].FileName, want)
		}
	}
}

func TestFitPath_SameFolderForEveryFileOfASection(t *testing.T) {
	old := pathGOOS
	pathGOOS = "windows"
	t.Cleanup(func() { pathGOOS = old })
	course := "ESTRUCTURAS DE DATOS Y ALGORITMOS - ICC306 - SECCION 1 - SEMESTRE 2026-2"
	section := "03 - Unidad 3 Arboles binarios de busqueda y sus recorridos"
	out := filepath.Join(t.TempDir(), strings.Repeat("d", 20))
	files := []string{"a.pdf", "Guia.pdf", strings.Repeat("m", 60) + ".pdf", strings.Repeat("n", 150) + ".pdf"}
	form := &tui.FormData{Token: testToken, Campus: "c.cl"}
	for i, f := range files {
		form.Items = append(form.Items,
			tui.Download{URL: fmt.Sprintf("https://c.cl/webservice/pluginfile.php/%d/%s", i, f), SubDir: course + "/" + section + "/"},
			tui.Download{URL: fmt.Sprintf("https://c.cl/webservice/pluginfile.php/n%d/%s", i, f), SubDir: course + "/" + section + "/Guias resueltas/"})
	}
	tasks, err := createTasks(form, out)
	if err != nil {
		t.Fatal(err)
	}
	sections := map[string]bool{}
	for i, task := range tasks {
		dir := task.OutputDir
		if i%2 == 1 {
			dir = filepath.Dir(dir) // the nested folder hangs from the same section
		}
		sections[dir] = true
		abs, _ := filepath.Abs(task.OutputDir)
		if n := utf8.RuneCountInString(abs) + 1 + utf8.RuneCountInString(task.FileName) + len(partSuffix); n > windowsPathBudget {
			t.Errorf("task %d path has %d characters", i, n)
		}
	}
	if len(sections) != 1 {
		t.Errorf("one section was split into %d folders: %v", len(sections), sections)
	}
}

// End to end: names that used to collide are downloaded in parallel and every
// file keeps its own contents.
func TestDownload_CollidingNamesKeepEveryFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "%PDF-"+strings.Repeat(r.URL.Path+"\n", 20000))
	}))
	t.Cleanup(srv.Close)
	long := strings.Repeat("a", 200)
	files := []string{"Guia.pdf", "Guia.pdf", "Guia%20%282%29.pdf", "%20Guia.pdf", long + "1.pdf", long + "2.pdf"}
	form := &tui.FormData{}
	for i, f := range files {
		form.Items = append(form.Items, tui.Download{URL: fmt.Sprintf("%s/%d/%s", srv.URL, i, f), SubDir: "Curso/01 - A/"})
	}
	out := t.TempDir()
	tasks, err := createTasks(form, out)
	if err != nil {
		t.Fatal(err)
	}
	for _, res := range initKernel(len(files), nil, false).Dispatch(context.Background(), tasks, nil) {
		if res.Err != nil {
			t.Errorf("%s: %v", res.URL, res.Err)
		}
	}
	saved, err := filepath.Glob(filepath.Join(out, "Curso", "01 - A", "*"))
	if err != nil {
		t.Fatal(err)
	}
	contents := map[string]bool{}
	for _, f := range saved {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		contents[string(b)] = true
	}
	if len(saved) != len(files) || len(contents) != len(files) {
		t.Errorf("%d files with %d different contents, want %d", len(saved), len(contents), len(files))
	}
}

// chdirToBase moves into a directory whose absolute path is exactly n
// characters long and returns it, so budgets do not depend on TMPDIR or on the
// depth of the checkout.
func chdirToBase(t *testing.T, n int) string {
	t.Helper()
	// Not t.TempDir(): it embeds the test name, which makes the path too long.
	// The removal is registered first so that it runs after t.Chdir is undone.
	short, err := os.MkdirTemp("", "p")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(short) })
	dir, err := filepath.EvalSymlinks(short)
	if err != nil {
		t.Fatal(err)
	}
	pad := n - utf8.RuneCountInString(dir) - 1
	if pad < 1 {
		t.Skipf("temporary directory is already longer than %d characters", n)
	}
	for pad > 100 {
		dir = filepath.Join(dir, strings.Repeat("p", 99))
		pad -= 100
	}
	dir = filepath.Join(dir, strings.Repeat("p", pad))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	return dir
}

// With -o . the budget must be measured against the absolute directory, and the
// shortened name (not the original one) is what the task carries.
func TestCreateTasks_WindowsShortNameUsesTheWholeBudget(t *testing.T) {
	old := pathGOOS
	pathGOOS = "windows"
	t.Cleanup(func() { pathGOOS = old })
	base := chdirToBase(t, 150)
	long := strings.Repeat("n", 120) + ".pdf"

	for _, out := range []string{".", base} {
		form := &tui.FormData{Token: testToken, Campus: "c.cl", Items: []tui.Download{
			{URL: "https://c.cl/webservice/pluginfile.php/1/" + long, SubDir: "Curso/"},
			{URL: "https://c.cl/webservice/pluginfile.php/2/" + long, SubDir: "Curso/"},
		}}
		tasks, err := createTasks(form, out)
		if err != nil {
			t.Fatal(err)
		}
		// 240 - 150 (base) - 1 - len(".moofetch.part") - len("Curso/") = 69
		for i, task := range tasks {
			if n := fullLen(base, "Curso/", task.FileName); n != windowsPathBudget {
				t.Errorf("-o %.1s task %d: %d characters, want %d (%q)", out, i, n, windowsPathBudget, task.FileName)
			}
			if filepath.Ext(task.FileName) != ".pdf" {
				t.Errorf("extension lost: %q", task.FileName)
			}
		}
		if !strings.HasSuffix(tasks[1].FileName, " (2).pdf") {
			t.Errorf("the number must survive the cut: %q", tasks[1].FileName)
		}
	}
}

// Each folder gets two thirds of what is left once the folders above it are
// counted, within fixed bounds.
func TestFitPath_FolderLimitsShrinkDownTheTree(t *testing.T) {
	base := chdirToBase(t, 100)
	// room = 240 - 100 - 1 - 14 - 40 = 85
	long := strings.Repeat("a", 100)
	sub, _ := fitPath("windows", base, long+"/"+long+"/"+long+"/", "a.pdf")
	var got []int
	for _, seg := range splitSegments(sub) {
		got = append(got, len(seg))
	}
	// 85*2/3 = 56; (85-57)*2/3 = 18; (28-19)*2/3 = 6, raised to the minimum 8.
	if want := []int{56, 18, minDirRunes}; !slices.Equal(got, want) {
		t.Errorf("folder lengths = %v, want %v", got, want)
	}
}
