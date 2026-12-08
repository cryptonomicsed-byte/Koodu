package rhythm

import "testing"

func TestGateTable(t *testing.T) {
	const sabbath = int64(780864) // block780000 Saturday
	const voidDay = int64(832272) // block day 363
	const jubilee = int64(786912) // block day 48
	const access = int64(781584)  // block day 11

	spawn, err := SpawnDecision(ClockBlock780000, sabbath, 0)
	if err != nil || spawn.Allowed || spawn.Reason != "sabbath_gate" || spawn.ValueMoved != 0 {
		t.Fatalf("spawn sabbath: %+v %v", spawn, err)
	}

	for _, kind := range []string{"settle", "audit", "reflect"} {
		got, err := Enforce(ClockBlock780000, sabbath, 0, Action{Type: kind, Amount: 5})
		if err != nil || !got.Allowed || got.Reason != "gate_clear" || got.ValueMoved != 0 {
			t.Fatalf("%s on sabbath: %+v %v", kind, got, err)
		}
	}
	held, err := Enforce(ClockBlock780000, sabbath, 0, Action{Type: "transfer", Amount: 5})
	if err != nil || held.Allowed || held.Reason != "sabbath_gate" {
		t.Fatalf("transfer on sabbath: %+v %v", held, err)
	}

	voidSpawn, err := SpawnDecision(ClockBlock780000, voidDay, 0)
	if err != nil || voidSpawn.Allowed || voidSpawn.Reason != "void_gate" {
		t.Fatalf("spawn void: %+v %v", voidSpawn, err)
	}
	voidPaid, err := Enforce(ClockBlock780000, voidDay, 0, Action{Type: "settle", Amount: 1})
	if err != nil || voidPaid.Allowed || voidPaid.Reason != "void_gate" || voidPaid.ValueMoved != 0 {
		t.Fatalf("void amount: %+v %v", voidPaid, err)
	}
	voidFree, err := Enforce(ClockBlock780000, voidDay, 0, Action{Type: "reflect", Amount: 0})
	if err != nil || !voidFree.Allowed {
		t.Fatalf("void zero amount: %+v %v", voidFree, err)
	}
	locked, err := TerminateDecision(ClockBlock780000, voidDay, 0)
	if err != nil || !locked.FundsLocked || locked.ValueMoved != 0 || locked.Allowed {
		t.Fatalf("terminate void: %+v %v", locked, err)
	}
	openEnd, err := TerminateDecision(ClockBlock780000, sabbath, 0)
	if err != nil || openEnd.FundsLocked || !openEnd.Allowed || openEnd.ValueMoved != 0 {
		t.Fatalf("terminate sabbath: %+v %v", openEnd, err)
	}

	debt, err := Enforce(ClockBlock780000, jubilee, 0, Action{Type: "collect_debt", Amount: 9})
	if err != nil || debt.Allowed || debt.Reason != "jubilee_gate" || debt.ValueMoved != 0 {
		t.Fatalf("jubilee debt: %+v %v", debt, err)
	}
	settle, err := Enforce(ClockBlock780000, jubilee, 0, Action{Type: "settle"})
	if err != nil || !settle.Allowed {
		t.Fatalf("jubilee settle: %+v %v", settle, err)
	}
	reset, err := JubileeDecision(ClockBlock780000, jubilee, 0)
	if err != nil || !reset.Allowed || reset.Status != "reset_ready" || reset.ValueMoved != 0 {
		t.Fatalf("jubilee ready: %+v %v", reset, err)
	}
	queued, err := JubileeDecision(ClockBlock780000, sabbath, 0)
	if err != nil || queued.Allowed || queued.Status != "queued" {
		t.Fatalf("jubilee queued: %+v %v", queued, err)
	}

	// Day 48 is a Saturday whose gate is the jubilee, so the Sabbath spawn
	// hold does not fire. That is the reference order, not a canon.
	spawnJ, err := SpawnDecision(ClockBlock780000, jubilee, 0)
	if err != nil || !spawnJ.Allowed || spawnJ.Gate != "JUBILEE_MAJOR" {
		t.Fatalf("spawn on jubilee saturday: %+v %v", spawnJ, err)
	}

	short := Action{Type: "transfer", Amount: 8, TitheRate: 0.25, TithePaid: 3}
	denied, err := Enforce(ClockBlock780000, access, 0, short)
	if err != nil || denied.Allowed || denied.Reason != "access_squared_tithe" || denied.ValueMoved != 0 {
		t.Fatalf("short tithe: %+v %v", denied, err)
	}
	if short.Amount != 8 {
		t.Fatal("enforce changed the amount")
	}
	paid := short
	paid.TithePaid = 4
	ok, err := Enforce(ClockBlock780000, access, 0, paid)
	if err != nil || !ok.Allowed || ok.ValueMoved != 0 {
		t.Fatalf("paid tithe: %+v %v", ok, err)
	}
}

func TestOtherClockDoesNotBorrowTheSabbath(t *testing.T) {
	// Height 780864 is Saturday only on the 780000 clock.
	js, err := SpawnDecision(ClockBlock0, 780864, 0)
	if err != nil || !js.Allowed || js.Gate != "NO_GATE" {
		t.Fatalf("block0 spawn: %+v %v", js, err)
	}
	// The same height on a Friday unix time is not a UTC Sabbath.
	utc, err := SpawnDecision(ClockUTCSaturday, 780864, 172799)
	if err != nil || !utc.Allowed || utc.Reason != "spawn_clear" {
		t.Fatalf("utc friday spawn: %+v %v", utc, err)
	}
	held, err := SpawnDecision(ClockUTCSaturday, 1, 172800)
	if err != nil || held.Allowed || held.Reason != "sabbath_gate" {
		t.Fatalf("utc saturday spawn: %+v %v", held, err)
	}
}

func TestNoValueMoves(t *testing.T) {
	action := Action{Type: "transfer", Amount: 1e9, TitheRate: 0.25, TithePaid: 0}
	got, err := Enforce(ClockBlock780000, 781584, 0, action)
	if err != nil {
		t.Fatal(err)
	}
	if got.ValueMoved != 0 || action.Amount != 1e9 {
		t.Fatalf("value moved: decision=%+v action=%+v", got, action)
	}
}
