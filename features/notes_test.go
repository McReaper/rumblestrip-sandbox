package features_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// WHY: the spec is what the owner approves, so it runs on the program
// people run, built from cmd/notes, not on its code called in memory. A
// scenario tagged @wip is approved but not built yet: it waits.
func TestTheProgramDoesWhatTheSpecSays(t *testing.T) {
	bin := build(t)
	suite := godog.TestSuite{
		ScenarioInitializer: func(sc *godog.ScenarioContext) { steps(sc, bin) },
		Options:             &godog.Options{Format: "pretty", Paths: []string{"."}, Tags: "~@wip", Strict: true, TestingT: t},
	}
	if suite.Run() != 0 {
		t.Fatal("the program doesn't do what the spec says")
	}
}

type world struct {
	bin     string
	dataDir string
	last    result
	agent   *mcp.ClientSession
}

type result struct {
	code   int
	stdout string
	stderr string
}

func steps(sc *godog.ScenarioContext, bin string) {
	w := &world{bin: bin}
	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		dir, err := os.MkdirTemp("", "notes-spec-")
		w.dataDir = dir
		return ctx, err
	})
	// WHY: godog hands the hook the failed step's error and reports it
	// already; the hook returns only its own, or the step's error is said
	// twice, as the hook's failure.
	sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		var err error
		if w.agent != nil {
			err = w.agent.Close()
		}
		return ctx, errors.Join(err, os.RemoveAll(w.dataDir))
	})
	sc.Step(`^I add the note "([^"]*)" with the text "([^"]*)"$`, w.addNote)
	sc.Step(`^I add a note whose title is (\d+) characters long$`, w.addLongNote)
	sc.Step(`^I add a note whose text is (\d+) characters long$`, w.addLongText)
	sc.Step(`^I run "([^"]*)"$`, w.runLine)
	sc.Step(`^the list shows the note "([^"]*)"$`, w.listShows)
	sc.Step(`^it is refused with "([^"]*)"$`, w.refusedWith)
	sc.Step(`^it exits with code (\d+)$`, w.exitsWith)
	sc.Step(`^an agent adds the note "([^"]*)"$`, w.agentAdds)
	sc.Step(`^the agent's list shows the note "([^"]*)"$`, w.agentListShows)
	sc.Step(`^I add the note "([^"]*)" tagged "([^"]*(?:" and "[^"]*)*)"$`, w.addTagged)
	sc.Step(`^I add a note with a tag (\d+) characters long$`, w.addLongTag)
	sc.Step(`^I add a note with (\d+) tags$`, w.addManyTags)
	sc.Step(`^the notes tagged "([^"]*)" are only "([^"]*)"$`, w.taggedAreOnly)
	sc.Step(`^the list shows the note "([^"]*)" tagged "([^"]*)"$`, w.listShowsTagged)
	sc.Step(`^the note "([^"]*)"$`, w.haveNote)
	sc.Step(`^I (?:pin|pinned) the note "([^"]*)"$`, w.pinNote)
	sc.Step(`^I unpin the note "([^"]*)"$`, w.unpinNote)
	sc.Step(`^I pin a note that doesn't exist$`, w.pinMissing)
	sc.Step(`^I pin the note with the id "([^"]*)"$`, w.pinID)
	sc.Step(`^the list shows "([^"]*)" then "([^"]*)"$`, w.listShowsInOrder)
	sc.Step(`^the list shows the note "([^"]*)" pinned$`, w.listShowsPinned)
}

func (w *world) addNote(ctx context.Context, title, body string) error {
	return w.run(ctx, "add-note", "--title="+title, "--body="+body)
}

func (w *world) addLongText(ctx context.Context, n int) error {
	return w.run(ctx, "add-note", "--title=Groceries", "--body="+strings.Repeat("x", n))
}

func (w *world) addLongNote(ctx context.Context, n int) error {
	return w.run(ctx, "add-note", "--title="+strings.Repeat("x", n))
}

func (w *world) runLine(ctx context.Context, line string) error {
	return w.run(ctx, strings.Fields(line)...)
}

func (w *world) listShows(ctx context.Context, title string) error {
	if err := w.run(ctx, "list-notes"); err != nil {
		return err
	}
	return listHas([]byte(w.last.stdout), title)
}

// WHY: the error reaches the owner's summary: what was wanted first, then
// the first line of what the program said, not its whole stderr.
func (w *world) refusedWith(message string) error {
	if w.last.code != 1 || !strings.Contains(w.last.stderr, message) {
		said, _, _ := strings.Cut(strings.TrimSpace(w.last.stderr), "\n")
		return fmt.Errorf("want a refusal saying %q; it said %q (exit %d)", message, said, w.last.code)
	}
	return nil
}

func (w *world) exitsWith(code int) error {
	if w.last.code != code {
		return fmt.Errorf("exit %d, want %d", w.last.code, code)
	}
	return nil
}

func (w *world) agentAdds(ctx context.Context, title string) error {
	c := mcp.NewClient(&mcp.Implementation{Name: "spec", Version: "0"}, nil)
	// WHY: the scenario's context ends before After closes the session, and
	// would kill the server before Close asks it to stop.
	s, err := c.Connect(ctx, &mcp.CommandTransport{Command: w.command(context.WithoutCancel(ctx), "mcp")}, nil)
	if err != nil {
		return err
	}
	w.agent = s
	_, err = w.call(ctx, "add_note", map[string]any{"title": title})
	return err
}

func (w *world) agentListShows(ctx context.Context, title string) error {
	data, err := w.call(ctx, "list_notes", map[string]any{})
	if err != nil {
		return err
	}
	return listHas(data, title)
}

func (w *world) call(ctx context.Context, tool string, args map[string]any) ([]byte, error) {
	res, err := w.agent.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", tool, err)
	}
	if res.IsError {
		return nil, fmt.Errorf("%s refused: %+v", tool, res.Content)
	}
	return json.Marshal(res.StructuredContent)
}

func listHas(data []byte, title string) error {
	var got struct {
		Notes []struct {
			Title string `json:"title"`
		} `json:"notes"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		return fmt.Errorf("the list %q: %w", data, err)
	}
	var titles []string
	for _, n := range got.Notes {
		titles = append(titles, n.Title)
	}
	if !slices.Contains(titles, title) {
		return fmt.Errorf("the list shows %q, not %q", titles, title)
	}
	return nil
}

func (w *world) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, w.bin, args...)
	cmd.Env = append(os.Environ(), "NOTES_DATA_DIR="+w.dataDir)
	return cmd
}

func (w *world) run(ctx context.Context, args ...string) error {
	var stdout, stderr bytes.Buffer
	cmd := w.command(ctx, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	var exit *exec.ExitError
	if err := cmd.Run(); err != nil && !errors.As(err, &exit) {
		return fmt.Errorf("notes %v: %w", args, err)
	}
	w.last = result{code: cmd.ProcessState.ExitCode(), stdout: stdout.String(), stderr: stderr.String()}
	return nil
}

func build(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "notes")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "../cmd/notes").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return bin
}

func (w *world) addWithTags(ctx context.Context, title string, tags ...string) error {
	args := []string{"add-note", "--title=" + title}
	for _, t := range tags {
		args = append(args, "--tags="+t)
	}
	return w.run(ctx, args...)
}

// WHY: one step binds "tagged "food"" and "tagged "food" and "home"": the
// pattern hands it the tags still joined by `" and "`.
func (w *world) addTagged(ctx context.Context, title, tags string) error {
	return w.addWithTags(ctx, title, strings.Split(tags, `" and "`)...)
}

func (w *world) addLongTag(ctx context.Context, n int) error {
	return w.addWithTags(ctx, "Groceries", strings.Repeat("x", n))
}

func (w *world) addManyTags(ctx context.Context, n int) error {
	tags := make([]string, n)
	for i := range tags {
		tags[i] = fmt.Sprintf("tag%d", i)
	}
	return w.addWithTags(ctx, "Groceries", tags...)
}

func (w *world) taggedAreOnly(ctx context.Context, tag, title string) error {
	if err := w.run(ctx, "list-notes", "--tag="+tag); err != nil {
		return err
	}
	notes, err := listed([]byte(w.last.stdout))
	if err != nil {
		return err
	}
	var titles []string
	for _, n := range notes {
		titles = append(titles, n.Title)
	}
	if !slices.Equal(titles, []string{title}) {
		return fmt.Errorf("the notes tagged %q are %q, not only %q", tag, titles, title)
	}
	return nil
}

func (w *world) listShowsTagged(ctx context.Context, title, tag string) error {
	if err := w.run(ctx, "list-notes"); err != nil {
		return err
	}
	notes, err := listed([]byte(w.last.stdout))
	if err != nil {
		return err
	}
	for _, n := range notes {
		if n.Title == title {
			if !slices.Equal(n.Tags, []string{tag}) {
				return fmt.Errorf("the list shows the note %q tagged %q, not %q", title, n.Tags, tag)
			}
			return nil
		}
	}
	return fmt.Errorf("the list doesn't show the note %q", title)
}

type listedNote struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Tags   []string `json:"tags"`
	Pinned bool     `json:"pinned"`
}

// WHY: a step that sets the scene must not fail quietly: a refused note
// would leave a later Then failing for a reason it doesn't say.
func (w *world) succeed(ctx context.Context, args ...string) error {
	if err := w.run(ctx, args...); err != nil {
		return err
	}
	if w.last.code != 0 {
		return fmt.Errorf("notes %v exited %d: %s", args, w.last.code, strings.TrimSpace(w.last.stderr))
	}
	return nil
}

func (w *world) haveNote(ctx context.Context, title string) error {
	return w.succeed(ctx, "add-note", "--title="+title)
}

func (w *world) list(ctx context.Context) ([]listedNote, error) {
	if err := w.succeed(ctx, "list-notes"); err != nil {
		return nil, err
	}
	return listed([]byte(w.last.stdout))
}

// WHY: people pin a note by its title in the spec, the program by its id:
// the step finds the id the list gives the title.
func (w *world) idOf(ctx context.Context, title string) (string, error) {
	notes, err := w.list(ctx)
	if err != nil {
		return "", err
	}
	for _, n := range notes {
		if n.Title == title {
			return n.ID, nil
		}
	}
	return "", fmt.Errorf("the list doesn't show the note %q", title)
}

func (w *world) pinNote(ctx context.Context, title string) error {
	id, err := w.idOf(ctx, title)
	if err != nil {
		return err
	}
	return w.succeed(ctx, "pin-note", "--id="+id)
}

func (w *world) unpinNote(ctx context.Context, title string) error {
	id, err := w.idOf(ctx, title)
	if err != nil {
		return err
	}
	return w.succeed(ctx, "pin-note", "--id="+id, "--unpin")
}

func (w *world) pinMissing(ctx context.Context) error {
	return w.run(ctx, "pin-note", "--id=nothing-here-20000101t000000")
}

func (w *world) pinID(ctx context.Context, id string) error {
	return w.run(ctx, "pin-note", "--id="+id)
}

func (w *world) listShowsInOrder(ctx context.Context, first, second string) error {
	notes, err := w.list(ctx)
	if err != nil {
		return err
	}
	var titles []string
	for _, n := range notes {
		titles = append(titles, n.Title)
	}
	if !slices.Equal(titles, []string{first, second}) {
		return fmt.Errorf("the list shows %q, not %q then %q", titles, first, second)
	}
	return nil
}

func (w *world) listShowsPinned(ctx context.Context, title string) error {
	notes, err := w.list(ctx)
	if err != nil {
		return err
	}
	for _, n := range notes {
		if n.Title == title {
			if !n.Pinned {
				return fmt.Errorf("the list shows the note %q, not pinned", title)
			}
			return nil
		}
	}
	return fmt.Errorf("the list doesn't show the note %q", title)
}

func listed(data []byte) ([]listedNote, error) {
	var got struct {
		Notes []listedNote `json:"notes"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		return nil, fmt.Errorf("the list %q: %w", data, err)
	}
	return got.Notes, nil
}
