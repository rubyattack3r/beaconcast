package timeline

import (
	"math"
	"testing"

	"github.com/rubyattack3r/beaconcast/scene"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestBuild(t *testing.T) {
	sc, err := scene.Parse(`
[timing]
start = 1
type_interval = 0.1
after_typing = 0.5
between = 2
hold = 3

[[command]]
input = "ab"
  [[command.event]]
  at = 1
  kind = "checkin"
  [[command.event]]
  at = 2
  kind = "output"
  text = "done"

[[command]]
input = "c"
`)
	if err != nil {
		t.Fatal(err)
	}
	tl := Build(sc)
	first := tl.Commands[0]
	if !near(first.Keys[1], 1.1) || !near(first.Enter, 1.7) || !near(first.Done, 3.7) {
		t.Fatalf("first command times: %+v", first)
	}
	second := tl.Commands[1]
	if !near(second.TypeStart, 5.7) || !near(second.Done, second.Enter) {
		t.Fatalf("second command times: %+v", second)
	}
	if !near(tl.Duration, second.Done+3) {
		t.Fatalf("duration %v", tl.Duration)
	}
	if len(tl.Checkins) != 3 || !near(tl.Checkins[1], 2.7) || !near(tl.Checkins[2], 3.7) {
		t.Fatalf("checkins %v", tl.Checkins)
	}
}

func TestSpeedScalesEverything(t *testing.T) {
	base := `
[[command]]
input = "ab"
  [[command.event]]
  at = 2
  kind = "output"
  text = "x"
`
	normal, _ := scene.Parse(base)
	fast, _ := scene.Parse("[timing]\nspeed = 2\n" + base)
	a, b := Build(normal), Build(fast)
	if !near(a.Duration, 2*b.Duration) || !near(a.Commands[0].Events[0], 2*b.Commands[0].Events[0]) {
		t.Fatalf("speed 2 durations: %v vs %v", a.Duration, b.Duration)
	}
}

func TestDurationOnlyCountsGapsBetweenCommands(t *testing.T) {
	const settings = "[timing]\nstart=0\ntype_interval=0\nafter_typing=0\nhold=1\nspeed=2\n"
	const command = "[[command]]\ninput='a'\n"
	for _, tc := range []struct {
		between, commands string
		want              float64
	}{
		{"1e20", command, 0.5},
		{"1199", command + command, 600},
	} {
		sc, err := scene.Parse(settings + "between=" + tc.between + "\n" + tc.commands)
		if err != nil {
			t.Error(err)
		} else if got := Build(sc).Duration; got != tc.want {
			t.Errorf("duration = %v, want %v", got, tc.want)
		}
	}
	if _, err := scene.Parse(settings + "between=1200\n" + command + command); err == nil {
		t.Error("accepted a loop longer than 600 seconds")
	}
}

func TestDecimalLoopLimit(t *testing.T) {
	const input = "[timing]\nstart=50.84\nspeed=0.1\ntype_interval=0\nbetween=0\nhold="
	const command = "\n[[command]]\ninput='a'"
	sc, err := scene.Parse(input + "8.71" + command)
	if err != nil {
		t.Fatal(err)
	}
	if got := Build(sc).Duration; got != 600 {
		t.Fatalf("duration = %.17g", got)
	}
	if _, err := scene.Parse(input + "8.71000001" + command); err == nil {
		t.Error("accepted overlong loop")
	}
}
