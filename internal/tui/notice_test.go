package tui

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
)

type lockedBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// captureForms records what the forms draw, with the alternate screen on or off.
func captureForms(t *testing.T, altScreen string) *lockedBuffer {
	t.Helper()
	t.Setenv("MOOFETCH_ALTSCREEN", altScreen)
	t.Setenv("TERM", "xterm")
	out := &lockedBuffer{}
	testOutput = out
	t.Cleanup(func() { testOutput = nil })
	return out
}

var wrongCredKeys = []string{"alumno", keyEnter, "mala", keyEnter}

const badLogin = "Usuario o contraseña incorrectos."

func TestNotice_ShownAboveTheNextFormOnTheAltScreen(t *testing.T) {
	out := captureForms(t, "1")
	var rec apiRecorder
	var notice strings.Builder
	scriptedInputs(t, apiAuthKeys, wrongCredKeys, []string{keyDown, keyCtrlC}) // keyDown: let a frame be drawn

	_, err := RunInteractiveFormWithAuth(context.Background(), apiOptions(&rec, &notice), false)
	if !errors.Is(err, ErrFormAborted) {
		t.Fatalf("want ErrFormAborted, got %v", err)
	}
	if got := out.String(); !strings.Contains(got, badLogin) || !strings.Contains(got, "¿Qué quieres hacer?") {
		t.Errorf("the menu must show why it appeared:\n%s", got)
	}
	if !strings.Contains(notice.String(), badLogin) {
		t.Error("the message must also stay in the normal screen")
	}
}

// The form under the notice must still work: retry, log in and move on.
func TestNotice_FormUnderItStillAnswers(t *testing.T) {
	out := captureForms(t, "1")
	var rec apiRecorder
	var notice strings.Builder
	scriptedInputs(t, apiAuthKeys, wrongCredKeys, []string{keyEnter},
		[]string{keyEnter, canaryPass, keyEnter}, []string{keyCtrlC})

	_, err := RunInteractiveFormWithAuth(context.Background(), apiOptions(&rec, &notice), false)
	if !errors.Is(err, ErrFormAborted) {
		t.Fatalf("want ErrFormAborted, got %v", err)
	}
	if len(rec.logins) != 2 || rec.courses != 1 {
		t.Errorf("logins = %v, courses = %d", rec.logins, rec.courses)
	}
	if strings.Contains(out.String(), canaryPass) {
		t.Error("the password must never be drawn")
	}
}

func TestNotice_NotRepeatedWithoutTheAltScreen(t *testing.T) {
	out := captureForms(t, "0")
	var rec apiRecorder
	var notice strings.Builder
	scriptedInputs(t, apiAuthKeys, wrongCredKeys, []string{keyDown, keyCtrlC}) // keyDown: let a frame be drawn

	_, _ = RunInteractiveFormWithAuth(context.Background(), apiOptions(&rec, &notice), false)
	if strings.Contains(out.String(), badLogin) {
		t.Error("inline forms leave the message on screen: do not draw it twice")
	}
}

func TestNoticed_LeavesRoomForTheNoticeAndHidesWithTheForm(t *testing.T) {
	form := newForm(huh.NewGroup(huh.NewInput().Title("Pregunta")))
	m := &noticed{form: form, text: "línea uno\nlínea dos"}
	m.Init()
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 20})
	view := m.View()
	if !strings.Contains(view, "línea dos") || !strings.Contains(view, "Pregunta") {
		t.Errorf("view = %q", view)
	}
	if h := strings.Count(view, "\n") + 1; h > 20 {
		t.Errorf("the view is %d rows on a 20 row terminal", h)
	}
	form.State = huh.StateCompleted
	if strings.Contains(m.View(), "línea uno") {
		t.Error("a finished form must not leave the notice behind")
	}
}

func TestRecentNotices_KeepsTheLastOnesOnce(t *testing.T) {
	unshown = nil
	var out strings.Builder
	n := noticeRecorder{out: &out}
	for _, line := range []string{"1", "2", "3", "4", "5", "6", "7"} {
		_, _ = n.Write([]byte(line + "\n"))
	}
	if got := takeNotices(); got != "3\n4\n5\n6\n7" {
		t.Errorf("takeNotices() = %q", got)
	}
	if takeNotices() != "" {
		t.Error("a notice is shown once")
	}
	if out.String() != "1\n2\n3\n4\n5\n6\n7\n" {
		t.Errorf("everything must reach the terminal: %q", out.String())
	}
}
