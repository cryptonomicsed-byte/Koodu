package rhythm

// Action is a proposed act. Amount is only a figure for the gate to read.
// This package never adds, subtracts, or sends that figure.
type Action struct {
	Type      string
	Amount    float64
	TitheRate float64
	TithePaid float64
}

// Decision is an allow or a hold. ValueMoved is always 0.
type Decision struct {
	Allowed     bool
	Reason      string
	Clock       string
	Gate        string
	FundsLocked bool
	Status      string
	ValueMoved  float64
}

func decide(day Day, allowed bool, reason string) Decision {
	return Decision{
		Allowed:    allowed,
		Reason:     reason,
		Clock:      day.Clock,
		Gate:       day.Gate,
		ValueMoved: 0,
	}
}

// SpawnDecision refuses a new agent on a Sabbath or Void gate.
// Funding and the tithe stay in the Julia wallet module.
func SpawnDecision(clock string, height, unix int64) (Decision, error) {
	day, err := Answer(clock, height, unix)
	if err != nil {
		return Decision{}, err
	}
	switch day.Gate {
	case "SABBATH":
		return decide(day, false, "sabbath_gate"), nil
	case "VOID":
		return decide(day, false, "void_gate"), nil
	default:
		return decide(day, true, "spawn_clear"), nil
	}
}

// TerminateDecision locks funds on a Void day and does not name a payee.
// A real transfer stays in the Julia wallet module.
func TerminateDecision(clock string, height, unix int64) (Decision, error) {
	day, err := Answer(clock, height, unix)
	if err != nil {
		return Decision{}, err
	}
	if day.Gate == "VOID" {
		d := decide(day, false, "void_funds_locked")
		d.FundsLocked = true
		return d, nil
	}
	return decide(day, true, "termination_clear"), nil
}

// JubileeDecision says whether a reset is ready. It does not forgive a balance.
func JubileeDecision(clock string, height, unix int64) (Decision, error) {
	day, err := Answer(clock, height, unix)
	if err != nil {
		return Decision{}, err
	}
	if day.Gate != "JUBILEE_MAJOR" {
		d := decide(day, false, "jubilee_queued")
		d.Status = "queued"
		return d, nil
	}
	d := decide(day, true, "jubilee_ready")
	d.Status = "reset_ready"
	return d, nil
}

// Enforce applies the action locks from toc_enforcement.jl
// enforce_gate_constraints. TithePaid is compared, never collected.
func Enforce(clock string, height, unix int64, action Action) (Decision, error) {
	day, err := Answer(clock, height, unix)
	if err != nil {
		return Decision{}, err
	}
	if day.Gate == "SABBATH" && action.Type != "settle" && action.Type != "audit" && action.Type != "reflect" {
		return decide(day, false, "sabbath_gate"), nil
	}
	if day.Gate == "VOID" && action.Amount > 0 {
		return decide(day, false, "void_gate"), nil
	}
	if day.Gate == "ACCESS_SQUARED" && action.Amount > 0 {
		need := action.Amount * action.TitheRate * 2
		if action.TithePaid < need {
			return decide(day, false, "access_squared_tithe"), nil
		}
	}
	if day.Gate == "JUBILEE_MAJOR" && action.Type == "collect_debt" {
		return decide(day, false, "jubilee_gate"), nil
	}
	return decide(day, true, "gate_clear"), nil
}
