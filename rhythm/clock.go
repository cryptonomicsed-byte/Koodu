package rhythm

import (
	"fmt"
	"time"
)

const (
	// ClockBlock780000 is the Julia sacred_time.jl calendar.
	// Day 0 is block 780000. Weekday 0 is Sunday. Sabbath is weekday 6.
	ClockBlock780000 = "block780000"
	// ClockBlock0 is the btc-time.js calendar.
	// Day 0 is block 0. Weekday 0 is Sunday. Sabbath is weekday 6.
	ClockBlock0 = "block0"
	// ClockUTCSaturday is the civil UTC date. Sabbath is Saturday.
	// Height is stored and then ignored.
	ClockUTCSaturday = "utc_saturday"

	blocksPerDay  = 144
	blocksPerWeek = blocksPerDay * 7
	genesis780000 = 780000
)

var weekdayNames = [...]string{
	"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday",
}

// Day is one clock's answer. Fields that clock does not define are -1.
type Day struct {
	Clock       string
	Height      int64
	Unix        int64
	BlockDay    int64
	Weekday     int
	WeekdayName string
	Sabbath     bool
	Tick        int
	Minute      int
	Gate        string
	GatePublic  string
}

func emptyDay() Day {
	return Day{Weekday: -1, BlockDay: -1, Tick: -1, Minute: -1}
}

// Answer reports the day for clock at height and unix.
// Block clocks use height and ignore unix.
// utc_saturday uses unix and ignores height.
// The caller names the clock. This function does not choose one.
func Answer(clock string, height, unix int64) (Day, error) {
	switch clock {
	case ClockBlock780000:
		return answerBlock780000(height, unix)
	case ClockBlock0:
		return answerBlock0(height, unix)
	case ClockUTCSaturday:
		return answerUTC(height, unix)
	default:
		return emptyDay(), fmt.Errorf("unknown clock %q", clock)
	}
}

func answerBlock780000(height, unix int64) (Day, error) {
	if height < genesis780000 {
		return emptyDay(), fmt.Errorf("height %d is before the block780000 clock, which starts at %d", height, genesis780000)
	}
	relative := height - genesis780000
	day := relative / blocksPerDay
	tick := int(relative % blocksPerDay)
	dow := int(day % 7)
	d := baseDay(ClockBlock780000, height, unix, day, dow)
	d.Tick = tick
	// sacred_time.jl: minute = floor(tick / 0.1)
	d.Minute = tick * 10
	return d, nil
}

func answerBlock0(height, unix int64) (Day, error) {
	if height < 0 {
		return emptyDay(), fmt.Errorf("height %d is negative", height)
	}
	// btc-time.js weekday: floor((height % 1008) / 144) == floor(height/144) % 7.
	day := height / blocksPerDay
	dow := int((height % blocksPerWeek) / blocksPerDay)
	return baseDay(ClockBlock0, height, unix, day, dow), nil
}

func answerUTC(height, unix int64) (Day, error) {
	if unix < 0 {
		return emptyDay(), fmt.Errorf("unix %d is negative", unix)
	}
	// Go's time.Weekday is Sunday=0 … Saturday=6, in UTC.
	dow := int(time.Unix(unix, 0).UTC().Weekday())
	d := emptyDay()
	d.Clock = ClockUTCSaturday
	d.Height = height
	d.Unix = unix
	d.Weekday = dow
	d.WeekdayName = weekdayNames[dow]
	d.Sabbath = dow == 6
	// No block-day spiral on this clock. Sabbath is the only gate it sets.
	if d.Sabbath {
		d.Gate = "SABBATH"
		d.GatePublic = "SABBATH"
	} else {
		d.Gate = "NO_GATE"
		d.GatePublic = "NO GATE"
	}
	return d, nil
}

func baseDay(clock string, height, unix, day int64, dow int) Day {
	d := emptyDay()
	d.Clock = clock
	d.Height = height
	d.Unix = unix
	d.BlockDay = day
	d.Weekday = dow
	d.WeekdayName = weekdayNames[dow]
	d.Sabbath = dow == 6
	d.Gate, d.GatePublic = spiralGate(day, dow)
	return d
}

// spiralGate follows sacred_time.jl check_gate on this clock's own day count.
func spiralGate(day int64, dow int) (string, string) {
	if day%364 == 363 {
		return "VOID", "VOID"
	}
	if day%343 == 342 {
		return "CAPSTONE", "CAPSTONE"
	}
	veil := day%350 + 1
	if veil%12 == 0 {
		return "ACCESS_SQUARED", "Access²"
	}
	if day%49 == 48 {
		return "JUBILEE_MAJOR", "JUBILEE MAJOR"
	}
	if dow == 6 {
		return "SABBATH", "SABBATH"
	}
	return "NO_GATE", "NO GATE"
}
