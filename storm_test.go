package stormports

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

var rolls = strings.Fields("0 2 3 4 5 6 7 8 9 10 11 12")

func policy(t *testing.T) (*starlark.Thread, starlark.StringDict) {
	t.Helper()
	thread := &starlark.Thread{Name: "storm"}
	thread.SetMaxExecutionSteps(100000)
	g, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "pack/storm.star", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return thread, g
}

// specscore:verifies feature/storm-ports#ac:every-roll
func TestModel(t *testing.T) {
	out, err := exec.Command("lean", "-DwarningAsError=true", "--run", "pack/Storm.lean").CombinedOutput()
	if err != nil {
		t.Fatalf("Lean: %s (%v)", out, err)
	}
	var want []string
	for _, name := range []string{"success", "rejection", "once"} {
		want = append(want, "'"+name+"' depends on axioms: [propext]")
	}
	thread, g := policy(t)
	for _, roll := range rolls {
		for _, price := range []string{"port", "regular"} {
			got, err := starlark.Call(thread, g["propose"], starlark.Tuple{starlark.String(roll), starlark.String(price)}, nil)
			if err != nil {
				t.Fatal(err)
			}
			facts := roll + " " + price
			effect := "|open|spent|storm-ports#req:closed-ports storm-ports.open " + facts
			if got == starlark.String("closed") {
				effect = "|closed|ready"
			}
			want = append(want, facts+" ready"+effect, facts+" spent|spent|spent")
		}
	}
	for _, roll := range rolls {
		n, _ := strconv.Atoi(roll)
		want = append(want, "ask ports "+roll+"|"+ask(t, thread, g, n))
	}
	if got := strings.TrimSpace(string(out)); got != strings.Join(want, "\n") {
		t.Fatalf("Lean and Starlark disagree\n%s\n%s", got, strings.Join(want, "\n"))
	}
}

// ask puts the game's question. A closed port comes with a reason.
func ask(t *testing.T, thread *starlark.Thread, g starlark.StringDict, roll int) string {
	t.Helper()
	facts := starlark.NewDict(1)
	_ = facts.SetKey(starlark.String("roll"), starlark.MakeInt(roll))
	answer, err := starlark.Call(thread, g["ports"], starlark.Tuple{facts}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if answer == starlark.None {
		return "open"
	}
	reason, _ := starlark.AsString(answer)
	return "closed " + reason
}

// specscore:verifies feature/storm-ports#ac:storm-turn
func TestAnswer(t *testing.T) {
	thread, g := policy(t)
	for roll := range 13 {
		want := "open"
		if roll == 7 {
			want = "closed Closed this turn"
		}
		if got := ask(t, thread, g, roll); got != want {
			t.Errorf("roll %d: %s, want %s", roll, got, want)
		}
	}
}
