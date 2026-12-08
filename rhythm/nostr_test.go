package rhythm

import (
	"encoding/json"
	"strings"
	"testing"
)

func pubkey() string { return strings.Repeat("a", 64) }

func at(v int64) *int64 { return &v }

func TestCanonicalSerializationKeepsRawUTF8(t *testing.T) {
	content := "Òrìṣà Ògún"
	got := CanonicalSerialize(pubkey(), 1700000000, 30174, nil, content)
	if !strings.Contains(got, content) {
		t.Fatalf("diacritics were escaped: %s", got)
	}
	if strings.Contains(got, `\u`) {
		t.Fatalf("non-ASCII was escaped: %s", got)
	}
	if EventID(pubkey(), 1700000000, 30174, nil, content) != "e24b148552d35adf425c92e2e701ee3be6b4c86dbfd5fa2cc84a4c922250ac3b" {
		t.Fatalf("id %s", EventID(pubkey(), 1700000000, 30174, nil, content))
	}
}

func TestEventIDFieldOrder(t *testing.T) {
	got := CanonicalSerialize(pubkey(), 1700000000, 30174, [][]string{{"d", "abc"}}, "x")
	want := `[0,"` + pubkey() + `",1700000000,30174,[["d","abc"]],"x"]`
	if got != want {
		t.Fatalf("got %s", got)
	}
}

func TestEventIDChangesWhenAFieldChanges(t *testing.T) {
	base := EventID(pubkey(), 1700000000, 30174, [][]string{}, "x")
	if base == EventID(pubkey(), 1700000000, 30174, [][]string{}, "y") {
		t.Fatal("content")
	}
	if base == EventID(pubkey(), 1700000001, 30174, [][]string{}, "x") {
		t.Fatal("time")
	}
	if base == EventID(pubkey(), 1700000000, 47001, [][]string{}, "x") {
		t.Fatal("kind")
	}
	if base == EventID(pubkey(), 1700000000, 30174, [][]string{{"d", "a"}}, "x") {
		t.Fatal("tags")
	}
}

func TestPublishableKinds(t *testing.T) {
	if !IsPublishable(KindAgentEngram) || !IsPublishable(KindClaim) || !IsPublishable(KindAuth) {
		t.Fatal("emitted kinds must be publishable")
	}
	if IsPublishable(31337) || IsPublishable(7) || IsPublishable(1) {
		t.Fatal("false means not ours, not that a relay refuses the kind")
	}
}

func TestUnadmittedKindAndBadPubkey(t *testing.T) {
	_, err := BuildUnsignedEvent(pubkey(), 31337, "{}", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "is not one Kóòdù publishes under") {
		t.Fatal(err)
	}
	_, err = BuildUnsignedEvent("nope", KindClaim, "{}", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "64 hex characters") {
		t.Fatal(err)
	}
	_, err = BuildUnsignedEvent(strings.Repeat("z", 64), KindClaim, "{}", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "64 hex characters") {
		t.Fatal(err)
	}
}

func TestUnsignedEventHasNoSignature(t *testing.T) {
	ev, err := BuildUnsignedEvent(pubkey(), KindClaim, "{}", nil, at(1700000000))
	if err != nil {
		t.Fatal(err)
	}
	if ev.ID == "" || ev.Pubkey == "" || ev.CreatedAt != 1700000000 || ev.Kind != KindClaim || ev.Tags == nil || ev.Content != "{}" {
		t.Fatalf("%+v", ev)
	}
	if ev.ID != EventID(ev.Pubkey, ev.CreatedAt, ev.Kind, ev.Tags, ev.Content) {
		t.Fatal("id does not match the canonical form")
	}
}

func TestGateEngramTagsAndBody(t *testing.T) {
	record := GateRecord{
		Ritual: "ojo-ogun-forge", Day: "Friday", Domain: "Run",
		Element: "Earth + Metal", Allowed: true, Reason: "within the Run window",
	}
	ev, err := GateEngram(pubkey(), record, pubkey(), "deadbeef", at(1700000000))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, tag := range ev.Tags {
		names[tag[0]] = true
	}
	if !names["d"] || !names["p"] || ev.Kind != KindAgentEngram {
		t.Fatalf("%+v", ev)
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(ev.Content), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["domain"] != "Run" || decoded["allowed"] != true {
		t.Fatalf("%s", ev.Content)
	}
}

func TestEngramRefusesARawSlug(t *testing.T) {
	_, err := GateEngram(pubkey(), GateRecord{Ritual: "r", Day: "Friday", Domain: "Run", Element: "Earth", Allowed: true}, pubkey(), "", nil)
	if err == nil || !strings.Contains(err.Error(), "must be HMACd by the key owner") {
		t.Fatal(err)
	}
}

func TestSlugNamespaceAndYoruba(t *testing.T) {
	plain, err := SlugGate("forge", "Friday")
	if err != nil || !strings.HasPrefix(plain, "mem/koodu/") {
		t.Fatal(err, plain)
	}
	slug, err := SlugGate("ọjọ́-ògún-forge", "Friday")
	if err != nil {
		t.Fatal(err)
	}
	if slug != "mem/koodu/gate/friday/ojo-ogun-forge" || !ValidateSlug(slug) {
		t.Fatal(slug)
	}
}

func TestSlugGrammar(t *testing.T) {
	if !ValidateSlug("mem/koodu/gate/friday/forge") {
		t.Fatal("valid slug rejected")
	}
	if ValidateSlug("mem/koodu/gate/Friday/forge") {
		t.Fatal("capitals")
	}
	if ValidateSlug("mem/koodu/gate/friday/ọjọ́") {
		t.Fatal("diacritics")
	}
	if ValidateSlug("mem/koodu//forge") {
		t.Fatal("empty segment")
	}
	if ValidateSlug("koodu/gate") {
		t.Fatal("prefix")
	}
	if ValidateSlug("mem/koodu/" + strings.Repeat("x", 65)) {
		t.Fatal("segment length")
	}
}

func TestNormaliseFold(t *testing.T) {
	checks := map[string]string{
		"Ọ̀rúnmìlà":     "orunmila",
		"Ọjọ́ Ẹtì":      "ojo-eti",
		"Earth + Metal": "earth-metal",
	}
	for in, want := range checks {
		got, err := NormalizeSlugSegment(in)
		if err != nil || got != want {
			t.Fatalf("%q -> %q (%v), want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"!!!", ""} {
		_, err := NormalizeSlugSegment(bad)
		if err == nil || !strings.Contains(err.Error(), "normalises to nothing") {
			t.Fatal(bad, err)
		}
	}
}

func TestClaimNeedsAFalsifier(t *testing.T) {
	_, err := GateClaim(pubkey(), "s", "", "r", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "requires a falsifier") {
		t.Fatal(err)
	}
	ev, err := GateClaim(pubkey(), "the forge ritual ran inside its Ògún window", "sha256:abc", "ọjọ́-ògún-forge", nil, at(1700000000))
	if err != nil {
		t.Fatal(err)
	}
	if ev.Kind != KindClaim {
		t.Fatal(ev.Kind)
	}
	found := false
	for _, tag := range ev.Tags {
		if tag[0] == "falsifier" && tag[1] == "sha256:abc" {
			found = true
		}
	}
	if !found {
		t.Fatal(ev.Tags)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(ev.Content), &body); err != nil {
		t.Fatal(err)
	}
	if body["half_life_secs"] != float64(86400) {
		t.Fatal(body)
	}
	if !strings.Contains(ev.Content, "Ògún") {
		t.Fatal("claim body escaped non-ASCII")
	}
}

func TestWireDomainStaysUniversal(t *testing.T) {
	record := GateRecord{
		Ritual: "divination-window", Day: "Wednesday", Domain: "Query",
		Element: "Ether", Allowed: true, Reason: "within the Query window",
	}
	ev, err := GateEngram(pubkey(), record, pubkey(), "abc", at(1700000000))
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(ev.Content), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["domain"] != "Query" {
		t.Fatal(decoded)
	}
	if strings.Contains(strings.ToLower(ev.Content), "orunmila") || strings.Contains(ev.Content, "Ọ̀rúnmìlà") {
		t.Fatal(ev.Content)
	}
	found := false
	for _, tag := range ev.Tags {
		if tag[0] == "domain" && tag[1] == "Query" {
			found = true
		}
	}
	if !found {
		t.Fatal(ev.Tags)
	}
}
