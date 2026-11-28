package game

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/nicholasjackson/tcgreplay/internal/names"
	"github.com/nicholasjackson/tcgreplay/internal/state"
	"github.com/nicholasjackson/tcgreplay/internal/store"
)

// SavedGameVersion is the saved-game file format this playmat writes.
// A later format must keep reading version 1.
const SavedGameVersion = 1

// MaxSavedGame caps a saved-game file's size.
const MaxSavedGame = 8 << 20

// OpponentName replaces the opponent's name in a saved imported game.
const OpponentName = "Opponent"

// SavedGame is one complete game in a file of its own: the whole event
// tree (every move, practice line and note), the import record when there
// is one, the branches whose draws repeat the real game's, the mode, and
// what a listing shows. The opponent's name of an imported game is already
// replaced with OpponentName. Opening it never runs the importer.
type SavedGame struct {
	Version  int                   `json:"tcgreplay_saved_game"`
	ID       string                `json:"id"`
	Saved    time.Time             `json:"saved"`
	Source   string                `json:"source"` // the log's source: import, play, ...
	Mode     Mode                  `json:"mode"`
	Players  map[state.Seat]string `json:"players,omitempty"`
	Owner    state.Seat            `json:"owner"`
	Labels   map[state.Seat]string `json:"labels,omitempty"`
	Result   state.Seat            `json:"result,omitempty"` // the winning seat, "" when unfinished or unknown
	Findings int                   `json:"findings"`
	LikeMain []string              `json:"draws_like_main,omitempty"`
	Record   *Record               `json:"record,omitempty"`
	Log      store.Snapshot        `json:"log"`
}

// savedIDRe is the form of a saved game's id.
var savedIDRe = regexp.MustCompile(`^sg-\d{8}-[0-9a-f]{8}$`)

// ValidSavedID reports whether id has a saved game's form.
func ValidSavedID(id string) bool { return savedIDRe.MatchString(id) }

func newSavedID(now time.Time) string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return "sg-" + now.UTC().Format("20060102") + "-" + hex.EncodeToString(b)
}

// SavedID returns the id the game is saved under, or "" if it never was.
func (g *Game) SavedID() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.savedID
}

// Saved returns the game as a SavedGame, with the opponent's name of an
// imported game removed. owner is the player's seat (an imported game's
// owner is always p1, whatever owner says). labels name each seat's deck
// for listings; a seat without one keeps the label of an earlier save, or
// defaults to its most-used attacking Pokémon. The first call gives the
// game its id, so later saves update the same file.
func (g *Game) Saved(owner state.Seat, labels map[state.Seat]string) (SavedGame, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now().UTC()
	if g.savedID == "" {
		g.savedID = newSavedID(now)
	}
	snap := g.log.Snapshot()
	if snap.Header.Source == "import" || owner == "" {
		owner = state.P1
	}
	sg := SavedGame{
		Version: SavedGameVersion,
		ID:      g.savedID,
		Saved:   now,
		Source:  snap.Header.Source,
		Mode:    g.mode,
		Owner:   owner,
		Log:     snap,
	}
	if g.record != nil {
		r := *g.record
		sg.Record = &r
	}
	for b, on := range g.likeMain {
		if on {
			sg.LikeMain = append(sg.LikeMain, b)
		}
	}
	slices.Sort(sg.LikeMain)
	for _, a := range snap.Annotations {
		if a.Finding != nil {
			sg.Findings++
		}
	}
	// The result, players and default labels come from the real game: the
	// main branch's head.
	mainSt := g.st
	if g.log.Current() != store.MainBranch {
		path, err := g.log.PathTo(g.log.Branches()[store.MainBranch])
		if err != nil {
			return SavedGame{}, err
		}
		if mainSt, err = state.Fold(path); err != nil {
			return SavedGame{}, err
		}
	}
	if w, _ := mainSt.Winner(); w != "" {
		sg.Result = w
	}
	sg.Players = map[state.Seat]string{}
	for _, seat := range []state.Seat{state.P1, state.P2} {
		if side := mainSt.Sides[seat]; side != nil && side.Name != "" {
			sg.Players[seat] = side.Name
		}
	}
	if g.labels == nil {
		g.labels = map[state.Seat]string{}
	}
	for seat, l := range labels {
		if l = strings.TrimSpace(l); l != "" {
			g.labels[seat] = l
		}
	}
	defaults := attackerLabels(snap, mainSt)
	sg.Labels = map[state.Seat]string{}
	for _, seat := range []state.Seat{state.P1, state.P2} {
		if l := g.labels[seat]; l != "" {
			sg.Labels[seat] = l
		} else if l := defaults[seat]; l != "" {
			sg.Labels[seat] = l
		}
	}
	if sg.Source == "import" {
		if opp := sg.Players[state.P2]; opp != "" {
			if err := scrubOpponent(&sg, sg.Players[state.P1], opp); err != nil {
				return SavedGame{}, err
			}
		}
	}
	return sg, nil
}

// attackRe matches a battle-log attack line: "<player>'s <Pokémon> used
// <attack> on ...".
var attackRe = regexp.MustCompile(`^.+?'s (.+?) used .+? on .+ for \d+ damage`)

// attackerLabels returns each seat's most-used attacking Pokémon: from the
// playmat's attack actions, or an imported game's battle-log attack lines.
// Ties go to the Pokémon that attacked first.
func attackerLabels(snap store.Snapshot, st *state.State) map[state.Seat]string {
	count := map[state.Seat]map[string]int{}
	var order []string
	add := func(seat state.Seat, name string) {
		if seat == "" || name == "" || name == "?" {
			return
		}
		if count[seat] == nil {
			count[seat] = map[string]int{}
		}
		if count[seat][name] == 0 {
			order = append(order, string(seat)+"\x00"+name)
		}
		count[seat][name]++
	}
	for _, a := range snap.Actions {
		switch {
		case a.Kind == "attack" && a.Source != "":
			add(a.Seat, st.Name(a.Source))
		case a.Kind == "log":
			if m := attackRe.FindStringSubmatch(a.Label); m != nil {
				add(a.Seat, m[1])
			}
		}
	}
	out := map[state.Seat]string{}
	best := map[state.Seat]int{}
	for _, k := range order {
		seat, name, _ := strings.Cut(k, "\x00")
		s := state.Seat(seat)
		if n := count[s][name]; n > best[s] {
			best[s], out[s] = n, name
		}
	}
	return out
}

// scrubOpponent replaces the opponent's name opp with OpponentName in every
// field of sg that can hold it, keeping the owner's name me intact. The
// setup names and opponent profiles are structured and changed exactly;
// free text (action labels, notes, findings, effects, branch names, the
// game id and the record's battle log) is changed as whole words. The
// record is sealed again.
func scrubOpponent(sg *SavedGame, me, opp string) error {
	rs := []names.Replacement{{Name: opp, With: OpponentName}}
	if me != "" && me != opp {
		rs = append(rs, names.Replacement{Name: me, With: me})
	}
	text := func(s string) string { return names.Replace(s, rs) }
	// The game id embeds the opponent's name lowercased, without the
	// characters an id cannot hold.
	idRs := []names.Replacement{{Name: strings.ToLower(nonID.ReplaceAllString(opp, "")), With: strings.ToLower(OpponentName)}}

	log := &sg.Log
	log.Header.Game = text(names.Replace(log.Header.Game, idRs))
	for i := range log.Events {
		e := &log.Events[i]
		var err error
		switch e.Type {
		case state.EvSetup:
			e.Payload, err = scrubSetup(e.Payload, opp)
		case state.EvAssume:
			e.Payload, err = scrubAssume(e.Payload, opp)
		case state.EvEffect:
			e.Payload, err = scrubEffect(e.Payload, text)
		}
		if err != nil {
			return fmt.Errorf("event %d: %w", e.ID, err)
		}
	}
	for i := range log.Actions {
		log.Actions[i].Label = scrubLabel(log.Actions[i].Label, opp, text)
	}
	for i := range log.Annotations {
		a := &log.Annotations[i]
		a.Text = text(a.Text)
		if f := a.Finding; f != nil {
			f.What, f.Better, f.Principle = text(f.What), text(f.Better), text(f.Principle)
		}
	}
	if len(log.Branches) > 0 {
		branches := make(map[string]int, len(log.Branches))
		renamed := map[string]string{}
		for name, head := range log.Branches {
			n := text(name)
			if n != name {
				// A renamed branch must not take another branch's name.
				for base, k := n, 2; ; k++ {
					_, taken := branches[n]
					_, clash := log.Branches[n]
					if !taken && !clash {
						break
					}
					n = fmt.Sprintf("%s-%d", base, k)
				}
			}
			branches[n] = head
			renamed[name] = n
		}
		log.Branches = branches
		log.Current = renamed[log.Current]
		for i, b := range sg.LikeMain {
			sg.LikeMain[i] = renamed[b]
		}
	}
	for seat, name := range sg.Players {
		if name == opp {
			sg.Players[seat] = OpponentName
		}
	}
	for seat, l := range sg.Labels {
		sg.Labels[seat] = text(l)
	}
	if sg.Record != nil {
		r := *sg.Record
		r.Log = text(r.Log)
		r.Check = ""
		r = r.Seal()
		sg.Record = &r
	}
	return nil
}

// scrubLabel replaces opp in an action label. A label the importer cut at
// its length limit may end in part of the name; that part is dropped.
func scrubLabel(label, opp string, text func(string) string) string {
	label = text(label)
	if body, ok := strings.CutSuffix(label, "…"); ok {
		i := strings.LastIndexAny(body, " '(") + 1
		if tail := body[i:]; len(tail) >= 2 && tail != opp && strings.HasPrefix(opp, tail) {
			label = body[:i] + "…"
		}
	}
	return label
}

func scrubSetup(raw json.RawMessage, opp string) (json.RawMessage, error) {
	var p state.SetupPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	for seat, n := range p.Names {
		if n == opp {
			p.Names[seat] = OpponentName
		}
	}
	var err error
	if p.Profile, err = scrubProfile(p.Profile, opp); err != nil {
		return nil, err
	}
	return json.Marshal(p)
}

func scrubAssume(raw json.RawMessage, opp string) (json.RawMessage, error) {
	var p state.AssumePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	if len(p.Profile) == 0 {
		return raw, nil
	}
	var err error
	if p.Profile, err = scrubProfile(p.Profile, opp); err != nil {
		return nil, err
	}
	return json.Marshal(p)
}

func scrubEffect(raw json.RawMessage, text func(string) string) (json.RawMessage, error) {
	var p state.EffectPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	if t := text(p.Effect.Text); t != p.Effect.Text {
		p.Effect.Text = t
		return json.Marshal(p)
	}
	return raw, nil
}

// scrubProfile replaces the opponent field of an opponent profile, keeping
// every other field as it was.
func scrubProfile(raw json.RawMessage, opp string) (json.RawMessage, error) {
	if len(raw) == 0 {
		return raw, nil
	}
	var p map[string]json.RawMessage
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("opponent profile: %w", err)
	}
	var name string
	if v, ok := p["opponent"]; !ok || json.Unmarshal(v, &name) != nil || name != opp {
		return raw, nil
	}
	p["opponent"], _ = json.Marshal(OpponentName)
	return json.Marshal(p)
}

// JSON encodes the saved game, refusing one over MaxSavedGame.
func (sg SavedGame) JSON() ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(sg); err != nil {
		return nil, err
	}
	if b.Len() > MaxSavedGame {
		return nil, fmt.Errorf("this game is too big to save (%d MB; the limit is %d MB): remove some practice branches first", b.Len()>>20, MaxSavedGame>>20)
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}

// ErrSavedDamaged is returned for a saved-game file that cannot be read.
var ErrSavedDamaged = errors.New("the saved game is damaged and cannot be opened")

// ParseSaved decodes a saved-game file, refusing one of a newer version or
// without the saved-game marker.
func ParseSaved(b []byte) (SavedGame, error) {
	var sg SavedGame
	if err := json.Unmarshal(b, &sg); err != nil {
		return SavedGame{}, ErrSavedDamaged
	}
	switch {
	case sg.Version > SavedGameVersion:
		return SavedGame{}, fmt.Errorf("this saved game is version %d; this playmat reads version %d or older, so update the playmat to open it", sg.Version, SavedGameVersion)
	case sg.Version < 1:
		return SavedGame{}, ErrSavedDamaged
	}
	return sg, nil
}
