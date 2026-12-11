package tui

import (
	"errors"
	"io"
	"os"
	"strings"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// maxNotices is how many status lines are repeated above a form.
const maxNotices = 5

// The alternate screen hides everything printed before a form, including why it
// appeared (a wrong password, an expired session...). unshown keeps the status
// lines that no form has displayed yet.
var (
	unshownMu sync.Mutex
	unshown   []string
)

// noticeRecorder writes status messages to the terminal and remembers them for
// the next form.
type noticeRecorder struct{ out io.Writer }

func (n noticeRecorder) Write(p []byte) (int, error) {
	unshownMu.Lock()
	defer unshownMu.Unlock()
	unshown = append(unshown, strings.Split(strings.TrimRight(string(p), "\n"), "\n")...)
	if extra := len(unshown) - maxNotices; extra > 0 {
		unshown = unshown[extra:]
	}
	return n.out.Write(p)
}

// takeNotices returns the lines no form has shown yet and forgets them.
func takeNotices() string {
	unshownMu.Lock()
	defer unshownMu.Unlock()
	text := strings.Join(unshown, "\n")
	unshown = nil
	return text
}

var noticeStyle = lipgloss.NewStyle().Bold(true).
	Foreground(lipgloss.AdaptiveColor{Light: "#9A6700", Dark: "#F9E2AF"})

// noticed draws status lines above a form.
type noticed struct {
	form  *huh.Form
	text  string
	width int
}

func (m *noticed) banner() string {
	style := noticeStyle
	if m.width > 0 {
		style = style.Width(m.width)
	}
	return style.Render(m.text)
}

func (m *noticed) Init() tea.Cmd { return m.form.Init() }

func (m *noticed) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = size.Width
		size.Height = max(size.Height-lipgloss.Height(m.banner())-1, 1)
		msg = size
	}
	model, cmd := m.form.Update(msg)
	if f, ok := model.(*huh.Form); ok {
		m.form = f
	}
	return m, cmd
}

func (m *noticed) View() string {
	if m.form.State != huh.StateNormal {
		return m.form.View()
	}
	return m.banner() + "\n\n" + m.form.View()
}

// useNoticed reports whether a form needs the notices drawn with it. huh's
// accessible mode (TERM=dumb) never clears the screen.
func useNoticed(text string) bool {
	return text != "" && currentMode().AltScreen && os.Getenv("TERM") != "dumb"
}

// runNoticed is runHuh for a form with notices above it.
func runNoticed(form *huh.Form, text string) error {
	form.SubmitCmd = tea.Quit
	form.CancelCmd = tea.Interrupt
	opts := formProgramOptions()
	if testInput != nil {
		opts = append(opts, tea.WithInput(testInput()), tea.WithOutput(formOutput()))
	}
	_, err := tea.NewProgram(&noticed{form: form, text: text}, opts...).Run()
	if errors.Is(err, tea.ErrInterrupted) || form.State == huh.StateAborted {
		return ErrFormAborted
	}
	return err
}
