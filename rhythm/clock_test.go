package rhythm

import (
	"bytes"
	"os"
	"testing"
)

func TestGoldenBlock780000(t *testing.T) {
	day, err := Answer(ClockBlock780000, 780000, 999)
	if err != nil {
		t.Fatal(err)
	}
	if day.BlockDay != 0 || day.Weekday != 0 || day.WeekdayName != "Sunday" || day.Sabbath || day.Tick != 0 || day.Minute != 0 || day.Gate != "NO_GATE" {
		t.Fatalf("780000: %+v", day)
	}
	if day.Unix != 999 {
		t.Fatal("unix is stored and must not change the block day")
	}

	next, err := Answer(ClockBlock780000, 780001, 0)
	if err != nil {
		t.Fatal(err)
	}
	if next.BlockDay != 0 || next.Tick != 1 || next.Minute != 10 || next.Sabbath {
		t.Fatalf("780001: %+v", next)
	}

	sat, err := Answer(ClockBlock780000, 780864, 0)
	if err != nil {
		t.Fatal(err)
	}
	if sat.BlockDay != 6 || sat.Weekday != 6 || sat.WeekdayName != "Saturday" || !sat.Sabbath || sat.Gate != "SABBATH" {
		t.Fatalf("780864: %+v", sat)
	}
}

func TestGoldenBlock0(t *testing.T) {
	fri, err := Answer(ClockBlock0, 780000, 0)
	if err != nil {
		t.Fatal(err)
	}
	if fri.Weekday != 5 || fri.WeekdayName != "Friday" || fri.Sabbath || fri.BlockDay != 5416 {
		t.Fatalf("block0 780000: %+v", fri)
	}

	thu, err := Answer(ClockBlock0, 780864, 0)
	if err != nil {
		t.Fatal(err)
	}
	if thu.Weekday != 4 || thu.WeekdayName != "Thursday" || thu.Sabbath || thu.Gate != "NO_GATE" || thu.BlockDay != 5422 {
		t.Fatalf("block0 780864: %+v", thu)
	}
}

func TestHeight780864ClocksDisagree(t *testing.T) {
	julia, err := Answer(ClockBlock780000, 780864, 0)
	if err != nil {
		t.Fatal(err)
	}
	js, err := Answer(ClockBlock0, 780864, 0)
	if err != nil {
		t.Fatal(err)
	}
	if julia.WeekdayName != "Saturday" || !julia.Sabbath {
		t.Fatalf("block780000: %+v", julia)
	}
	if js.WeekdayName != "Thursday" || js.Sabbath {
		t.Fatalf("block0: %+v", js)
	}
	if julia.WeekdayName == js.WeekdayName {
		t.Fatal("the two block clocks must stay labeled apart")
	}
}

func TestUTCSaturdayIgnoresHeight(t *testing.T) {
	// 1970-01-03 is Saturday. The second before it is still Friday.
	const friday = int64(172799)
	const saturday = int64(172800)
	const saturdayEnd = saturday + 86399
	const sunday = int64(259200)

	fri, err := Answer(ClockUTCSaturday, 780864, friday)
	if err != nil {
		t.Fatal(err)
	}
	sat, err := Answer(ClockUTCSaturday, 780864, saturday)
	if err != nil {
		t.Fatal(err)
	}
	end, err := Answer(ClockUTCSaturday, 0, saturdayEnd)
	if err != nil {
		t.Fatal(err)
	}
	sun, err := Answer(ClockUTCSaturday, 780864, sunday)
	if err != nil {
		t.Fatal(err)
	}
	if fri.Sabbath || fri.WeekdayName != "Friday" || fri.Gate != "NO_GATE" {
		t.Fatalf("friday: %+v", fri)
	}
	if !sat.Sabbath || sat.WeekdayName != "Saturday" || sat.Gate != "SABBATH" {
		t.Fatalf("saturday: %+v", sat)
	}
	if !end.Sabbath {
		t.Fatalf("saturday end: %+v", end)
	}
	if sun.Sabbath || sun.WeekdayName != "Sunday" {
		t.Fatalf("sunday: %+v", sun)
	}
	otherHeight, err := Answer(ClockUTCSaturday, 0, saturday)
	if err != nil {
		t.Fatal(err)
	}
	if otherHeight.Sabbath != sat.Sabbath || otherHeight.Weekday != sat.Weekday {
		t.Fatal("utc sabbath changed when only the height changed")
	}
	if sat.BlockDay != -1 || sat.Tick != -1 {
		t.Fatal("utc clock must not invent a block day")
	}
}

func TestBlockClockIgnoresUnix(t *testing.T) {
	a, err := Answer(ClockBlock780000, 780864, 172799)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Answer(ClockBlock780000, 780864, 172800)
	if err != nil {
		t.Fatal(err)
	}
	if a.Sabbath != b.Sabbath || a.Weekday != b.Weekday || a.Gate != b.Gate {
		t.Fatal("block clock changed when only unix changed")
	}
}

func TestRejectedInputsDoNotInventAWeekday(t *testing.T) {
	day, err := Answer(ClockBlock780000, 779999, 0)
	if err == nil || day.Weekday != -1 || day.WeekdayName != "" {
		t.Fatalf("before genesis: day=%+v err=%v", day, err)
	}
	day, err = Answer(ClockBlock0, -1, 0)
	if err == nil || day.Weekday != -1 {
		t.Fatalf("negative height: %+v %v", day, err)
	}
	day, err = Answer(ClockUTCSaturday, 780864, -1)
	if err == nil || day.Weekday != -1 {
		t.Fatalf("negative unix: %+v %v", day, err)
	}
	day, err = Answer("canon", 780864, 0)
	if err == nil || day.WeekdayName != "" {
		t.Fatal("unknown clock must not pick a weekday")
	}
}

func TestClockDoesNotGuessHeight(t *testing.T) {
	for _, name := range []string{"clock.go", "gate.go"} {
		body, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(body, []byte("1700000000")) || bytes.Contains(body, []byte("time.Now")) {
			t.Fatalf("%s guesses a block height from the wall clock", name)
		}
	}
}

func TestSameInputsSameAnswer(t *testing.T) {
	a, err := Answer(ClockBlock780000, 780864, 10)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Answer(ClockBlock780000, 780864, 10)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("not pure: %+v vs %+v", a, b)
	}
}
