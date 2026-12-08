package rhythm

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	KindAgentEngram = 30174
	KindClaim       = 47001
	KindAuth        = 22242
	SlugPrefix      = "mem/koodu"
)

var (
	pubkeyRe  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	slugPart  = regexp.MustCompile(`^[a-z0-9_][a-z0-9_-]*$`)
	nonSlug   = regexp.MustCompile(`[^a-z0-9_-]+`)
	multiDash = regexp.MustCompile(`-{2,}`)
	edgeDash  = regexp.MustCompile(`^-+|-+$`)
)

// Event is a canonical unsigned Nostr event. It has no signature.
// This package holds no keys and does not talk to a relay.
type Event struct {
	ID        string
	Pubkey    string
	CreatedAt int64
	Kind      int
	Tags      [][]string
	Content   string
}

// IsPublishable reports whether kind is one this library emits.
// False means "not ours". It does not mean a relay would refuse the kind.
func IsPublishable(kind int) bool {
	return kind == KindAgentEngram || kind == KindClaim || kind == KindAuth
}

// CanonicalSerialize is the NIP-01 byte string: a JSON array with raw UTF-8,
// no \uXXXX escaping of non-ASCII letters.
func CanonicalSerialize(pubkey string, createdAt int64, kind int, tags [][]string, content string) string {
	var b strings.Builder
	b.WriteString("[0,")
	b.WriteString(jsString(pubkey))
	b.WriteByte(',')
	b.WriteString(strconv.FormatInt(createdAt, 10))
	b.WriteByte(',')
	b.WriteString(strconv.Itoa(kind))
	b.WriteByte(',')
	writeTags(&b, tags)
	b.WriteByte(',')
	b.WriteString(jsString(content))
	b.WriteByte(']')
	return b.String()
}

// EventID is the hex sha256 of the canonical form.
func EventID(pubkey string, createdAt int64, kind int, tags [][]string, content string) string {
	sum := sha256.Sum256([]byte(CanonicalSerialize(pubkey, createdAt, kind, tags, content)))
	return hex.EncodeToString(sum[:])
}

// BuildUnsignedEvent fills every field except a signature.
// A nil createdAt uses the current unix second, matching the JavaScript adapter.
// A nil tags list becomes an empty list.
func BuildUnsignedEvent(pubkey string, kind int, content string, tags [][]string, createdAt *int64) (Event, error) {
	if !IsPublishable(kind) {
		return Event{}, fmt.Errorf("kind %d is not one Kóòdù publishes under", kind)
	}
	if !pubkeyRe.MatchString(pubkey) {
		return Event{}, errors.New("pubkey must be 64 hex characters (x-only secp256k1)")
	}
	created := time.Now().Unix()
	if createdAt != nil {
		created = *createdAt
	}
	if tags == nil {
		tags = [][]string{}
	}
	return Event{
		ID:        EventID(pubkey, created, kind, tags, content),
		Pubkey:    pubkey,
		CreatedAt: created,
		Kind:      kind,
		Tags:      tags,
		Content:   content,
	}, nil
}

// GateRecord is the wire body of a gate decision.
// BTCHeight nil is JSON null.
type GateRecord struct {
	Ritual    string
	Day       string
	Domain    string
	Element   string
	Allowed   bool
	Reason    string
	BTCHeight *int64
}

// JSON encodes the record in the same key order as the JavaScript object.
func (g GateRecord) JSON() string {
	var b strings.Builder
	b.WriteString(`{"ritual":`)
	b.WriteString(jsString(g.Ritual))
	b.WriteString(`,"day":`)
	b.WriteString(jsString(g.Day))
	b.WriteString(`,"domain":`)
	b.WriteString(jsString(g.Domain))
	b.WriteString(`,"element":`)
	b.WriteString(jsString(g.Element))
	b.WriteString(`,"allowed":`)
	if g.Allowed {
		b.WriteString("true")
	} else {
		b.WriteString("false")
	}
	b.WriteString(`,"reason":`)
	b.WriteString(jsString(g.Reason))
	b.WriteString(`,"btc_height":`)
	if g.BTCHeight == nil {
		b.WriteString("null")
	} else {
		b.WriteString(strconv.FormatInt(*g.BTCHeight, 10))
	}
	b.WriteByte('}')
	return b.String()
}

// ValidateSlug matches minipae's slug grammar.
func ValidateSlug(slug string) bool {
	if len(slug) > 255 || !strings.HasPrefix(slug, "mem/") {
		return false
	}
	rest := slug[len("mem/"):]
	if rest == "" {
		return false
	}
	for _, part := range strings.Split(rest, "/") {
		if part == "" || len(part) > 64 || !slugPart.MatchString(part) {
			return false
		}
	}
	return true
}

// NormalizeSlugSegment folds one path segment into that grammar.
func NormalizeSlugSegment(segment string) (string, error) {
	folded := strings.ToLower(stripMarks(segment))
	folded = nonSlug.ReplaceAllString(folded, "-")
	folded = multiDash.ReplaceAllString(folded, "-")
	folded = edgeDash.ReplaceAllString(folded, "")
	if len(folded) > 64 {
		folded = folded[:64]
	}
	if folded == "" {
		return "", fmt.Errorf("slug segment %s normalises to nothing; it cannot be used as an engram address", jsString(segment))
	}
	return folded, nil
}

// SlugGate builds mem/koodu/gate/<day>/<ritual> after both parts are folded.
func SlugGate(ritual, day string) (string, error) {
	dayPart, err := NormalizeSlugSegment(day)
	if err != nil {
		return "", err
	}
	ritualPart, err := NormalizeSlugSegment(ritual)
	if err != nil {
		return "", err
	}
	slug := SlugPrefix + "/gate/" + dayPart + "/" + ritualPart
	if !ValidateSlug(slug) {
		return "", fmt.Errorf("built an invalid engram slug: %s", slug)
	}
	return slug, nil
}

// GateEngram builds the unsigned kind 30174 event.
// dTag must already be the HMAC. This package cannot compute it.
func GateEngram(pubkey string, record GateRecord, ownerPubkey, dTag string, createdAt *int64) (Event, error) {
	if dTag == "" {
		return Event{}, errors.New("dTag is required: the slug must be HMACd by the key owner, never published raw")
	}
	return BuildUnsignedEvent(pubkey, KindAgentEngram, record.JSON(), [][]string{
		{"d", dTag},
		{"p", ownerPubkey},
		{"domain", record.Domain},
		{"gates", strconv.FormatBool(record.Allowed)},
	}, createdAt)
}

// GateClaim builds the unsigned kind 47001 event.
// A nil halfLife uses 86400 seconds. An empty falsifier is refused.
func GateClaim(pubkey, statement, falsifier, ritual string, halfLife *int, createdAt *int64) (Event, error) {
	if falsifier == "" {
		return Event{}, errors.New("a Crucible claim requires a falsifier; Crucible rejects claims without one")
	}
	life := 86400
	if halfLife != nil {
		life = *halfLife
	}
	return BuildUnsignedEvent(pubkey, KindClaim, claimJSON(statement, falsifier, ritual, life), [][]string{
		{"falsifier", falsifier},
		{"ritual", ritual},
		{"half_life", strconv.Itoa(life)},
	}, createdAt)
}

func claimJSON(statement, falsifier, ritual string, halfLife int) string {
	var b strings.Builder
	b.WriteString(`{"statement":`)
	b.WriteString(jsString(statement))
	b.WriteString(`,"falsifier":`)
	b.WriteString(jsString(falsifier))
	b.WriteString(`,"ritual":`)
	b.WriteString(jsString(ritual))
	b.WriteString(`,"half_life_secs":`)
	b.WriteString(strconv.Itoa(halfLife))
	b.WriteByte('}')
	return b.String()
}

func writeTags(b *strings.Builder, tags [][]string) {
	b.WriteByte('[')
	for i, tag := range tags {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('[')
		for j, part := range tag {
			if j > 0 {
				b.WriteByte(',')
			}
			b.WriteString(jsString(part))
		}
		b.WriteByte(']')
	}
	b.WriteByte(']')
}

func jsString(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\u2028':
			b.WriteString(`\u2028`)
		case '\u2029':
			b.WriteString(`\u2029`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
