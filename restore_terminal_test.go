package tea

import (
	"io"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// Something else may have changed the terminal since the program got it back,
// so restoring it again has to turn the modes on again and repaint.
func TestRestoreTerminalTwiceRepaints(t *testing.T) {
	t.Parallel()

	pr, pw := io.Pipe()
	defer pw.Close() //nolint:errcheck
	var out safeBuffer
	p := NewProgram(stuckModel{}, WithInput(pr), WithOutput(&out), WithWindowSize(20, 5),
		WithEnvironment([]string{"TERM=xterm-256color"}), WithoutSignals())
	done := make(chan error, 1)
	go func() { _, err := p.Run(); done <- err }()
	if !waitForOutput(&out, "view") {
		t.Fatal("the program did not start")
	}

	for range 2 {
		before := len(out.since(0))
		if err := p.RestoreTerminal(); err != nil {
			t.Fatal(err)
		}
		if !waitForOutputSince(&out, before, "view") {
			t.Errorf("the view was not drawn again: %q", out.since(before))
		}
		for _, mode := range []string{ansi.SetModeAltScreenSaveCursor, ansi.HideCursor, ansi.SetModeBracketedPaste} {
			if !strings.Contains(out.since(before), mode) {
				t.Errorf("%q was not set again: %q", mode, out.since(before))
			}
		}
	}

	p.Quit()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	s := out.since(0)
	if push, pop := strings.Count(s, ansi.PushKittyKeyboard(1)), strings.Count(s, ansi.PopKittyKeyboard(1)); push != pop {
		t.Errorf("%d pushes and %d pops of the Kitty keyboard", push, pop)
	}
}

// Before Run there is nothing to restore, and reading the input already would
// take it from the program.
func TestRestoreTerminalBeforeRun(t *testing.T) {
	t.Parallel()

	pr, pw := io.Pipe()
	defer pw.Close() //nolint:errcheck
	m := newInputModel(nil)
	p := NewProgram(m, WithInput(pr), WithOutput(io.Discard), WithoutSignals())
	if err := p.RestoreTerminal(); err != nil {
		t.Fatal(err)
	}
	if p.cancelReader != nil {
		t.Error("the input is read before the program runs")
	}

	done := make(chan error, 1)
	go func() { _, err := p.Run(); done <- err }()
	_, _ = io.WriteString(pw, "a")
	m.expectKey(t, "a")
	p.Quit()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
