package main

// The performer: turns the written notes and a settings file into a performance,
// a list of timed events (each key going down and up, with its loudness, and the pedal).
// It follows scripts/k265/humanize_style.py rule for rule. The small random variations
// come from Go's own random numbers, so a performance is close to the Python one
// but not identical to it.

import (
	"encoding/json"
	"math"
	"math/rand"
	"os"
	"sort"
	"strconv"
)

// Style is the player: the general choices that hold for any piece. It is the "style"
// part of a settings file, and it is what a player file (--player) holds. Every field
// is optional. player.go turns the timing and loudness rules into the moment of every
// beat and the loudness of every bar; the rest is used directly by the performer.
type Style struct {
	// As recorded by the Python scripts.
	Echo     *bool   `json:"echo"`     // second passes softer
	Loudness bool    `json:"loudness"` // per-bar loudness is given (so no echo unless asked)
	Timing   bool    `json:"timing"`   // the time of every beat is given
	LHVel    float64 `json:"lh_vel"`   // the left hand louder (+) or softer (-)
	Trills   string  `json:"trills"`   // "all", "repeat", "first" or "none"
	Seed     int64   `json:"seed"`     // for the small random variations

	// Timing rules (used when a settings file has no beat_times).
	TempoFactor      float64            `json:"tempo_factor"`        // the piece's own tempo times this
	TempoFactorSkip  []string           `json:"tempo_factor_skip"`   // pieces (by name) played at their own tempo
	PhraseBars       int                `json:"phrase_bars"`         // bars in a phrase (8)
	MidPhrasePush    float64            `json:"mid_phrase_push"`     // a little faster in the middle of each phrase (0.03 = 3%)
	SlowBarsInPhrase map[string]float64 `json:"slow_bars_in_phrase"` // bar of the phrase (1-8) -> beats this much longer (1.07)
	SlowBars         map[string]float64 `json:"slow_bars"`           // the same by bar number of the piece (for one piece)
	FirstBar         float64            `json:"first_bar"`           // the first bar this much broader
	PenultimateBar   float64            `json:"penultimate_bar"`     // the bar before the last, likewise
	Ritardando       *struct {
		Bars int     `json:"bars"` // slow down gradually over this many bars before the last
		To   float64 `json:"to"`   // until beats are this much longer
	} `json:"ritardando"`
	FinalStretch []float64 `json:"final_stretch"` // the last bar: [inner beats x, whole bar x, plus seconds]

	// Loudness rules (used when a settings file has no bar_vel).
	BarVelInPhrase map[string]float64 `json:"bar_vel_in_phrase"` // bar of the phrase (1-8) -> louder (+) or softer (-)
	BarVel         map[string]float64 `json:"bar_vel"`           // the same by bar number of the piece

	// The player's touch. The defaults are the values the Python scripts have built in.
	MelodyVel        *float64           `json:"melody_vel"`        // loudness of the right hand before shaping (60)
	AccompanimentVel *float64           `json:"accompaniment_vel"` // and of the left (40)
	PhraseSwell      []float64          `json:"phrase_swell"`      // rise and fall over a phrase: [right, left] ([12, 6])
	BeatAccent       []float64          `json:"beat_accent"`       // [right on the beat, left on the beat, left off it] ([4, 3, -4])
	EchoVel          *float64           `json:"echo_vel"`          // a second pass, when echo is on (-10)
	Touch            map[string]float64 `json:"touch"`             // how long keys are held, as a share of the written length:
	// "melody" (0.82), "accompaniment" (0.78), "long" (half notes and longer, 0.92), "short" (sixteenths and shorter, 0.95)
	TimingJitter  *float64 `json:"timing_jitter"`  // random unevenness of each note's start, in seconds (0.007)
	VelJitter     *float64 `json:"vel_jitter"`     // random unevenness of loudness (3)
	MelodyLead    *float64 `json:"melody_lead"`    // the right hand this much ahead of the left, in seconds (0.008)
	Ornaments     string   `json:"ornaments"`      // "none": play mordents and turns as plain notes
	Reverb        string   `json:"reverb"`         // the room, when the settings file names none
	ScoreStaccato *bool    `json:"score_staccato"` // false: pass over the staccato dots written in the score
}

func value(p *float64, otherwise float64) float64 {
	if p != nil {
		return *p
	}
	return otherwise
}

func item(list []float64, i int, otherwise float64) float64 {
	if i < len(list) {
		return list[i]
	}
	return otherwise
}

func (st Style) touch(kind string, otherwise float64) float64 {
	if v, ok := st.Touch[kind]; ok {
		return v
	}
	return otherwise
}

// phraseBars is the length of a phrase in bars: 8 unless the style says otherwise.
func (st Style) phraseBars() int {
	if st.PhraseBars > 0 {
		return st.PhraseBars
	}
	return 8
}

// Settings is one performance's recipe, as saved in music/k265/midi/settings/.
type Settings struct {
	Piece         string    `json:"piece"`
	Reverb        string    `json:"reverb"`
	PeakDB        *float64  `json:"peak_db"`
	Style         Style     `json:"style"`
	TempoBPM      float64   `json:"tempo_bpm"`      // quarter notes a minute, when beat_times is not given
	GentleStart   bool      `json:"gentle_start"`   // ease into the first two bars (only without beat_times)
	ScoreStaccato *bool     `json:"score_staccato"` // false: pass over the staccato dots written in the score
	PlayRepeats   []bool    `json:"play_repeats"`   // which repeats are played (all, when absent)
	BeatTimes     []float64 `json:"beat_times"`     // the moment of every beat, in seconds
	BarVel        []float64 `json:"bar_vel"`        // louder or softer, for every played bar

	// Shaping. Bars are played bars, counted from 0.
	RHBarVel         []float64                       `json:"rh_bar_vel"`
	LHBarVel         []float64                       `json:"lh_bar_vel"`
	StaccatoBars     map[string][]int                `json:"staccato_bars"`
	StaccatoArt      *float64                        `json:"staccato_art"`
	ArtBars          map[string][][2]float64         `json:"art_bars"` // [bar, note length as a share of the written length]
	ArtLongNotes     bool                            `json:"art_long_notes"`
	TrillBars        []int                           `json:"trill_bars"`
	ExtraTrills      [][2]float64                    `json:"extra_trills"` // [bar, beat in the bar]
	LastBarArt       *float64                        `json:"last_bar_art"`
	VelFloor         *float64                        `json:"vel_floor"`
	LHTripletSwell   []float64                       `json:"lh_triplet_swell"`
	SixteenthVel     map[string]map[string][]float64 `json:"sixteenth_vel"`
	SeparateRepeated bool                            `json:"separate_repeated_notes"`
	BeatWarp         []float64                       `json:"beat_warp"`
	PedalBars        []int                           `json:"pedal_bars"`
	LegatoPedalBars  []int                           `json:"legato_pedal_bars"`
	FermataHolds     [][2]float64                    `json:"fermata_holds"` // [beat, extra seconds]
	EvenGraceBars    []int                           `json:"even_grace_bars"`
}

// playsStaccatoDots says whether the staccato dots in the score are played: yes,
// unless the settings file or the player says score_staccato: false.
func (s *Settings) playsStaccatoDots() bool {
	if s.ScoreStaccato != nil {
		return *s.ScoreStaccato
	}
	return s.Style.ScoreStaccato == nil || *s.Style.ScoreStaccato
}

func loadSettings(path string) (*Settings, map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	raw := map[string]any{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, nil, err
	}
	s, err := settingsFrom(raw)
	return s, raw, err
}

func settingsFrom(raw map[string]any) (*Settings, error) {
	data, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	s := &Settings{}
	return s, json.Unmarshal(data, s)
}

// Event is one message of the performance.
type Event struct {
	Time     float64 // seconds
	Kind     int     // 1 = key down; 0 = key up or pedal (at the same moment, these come first)
	Pedal    bool
	Pitch    int
	Velocity int // loudness of a key going down (1-127); for the pedal, 127 = down, 0 = up
}

// chance gives the small random variations. With plain set, it gives none
// (used to compare this program with the Python scripts).
type chance struct {
	r     *rand.Rand
	plain bool
}

func (c chance) gauss(sigma float64) float64 {
	if c.plain {
		return 0
	}
	return c.r.NormFloat64() * sigma
}
func (c chance) between(a, b float64) float64 {
	if c.plain {
		return (a + b) / 2
	}
	return a + (b-a)*c.r.Float64()
}
func (c chance) trillTurns() int { // 1, 1 or 2
	if c.plain {
		return 1
	}
	return []int{1, 1, 2}[c.r.Intn(3)]
}

var markLoudness = map[string]float64{"pp": -10, "p": 0, "mp": 4, "mf": 7, "f": 12, "ff": 16, "sf": 12, "fp": 0}

var cMajor = map[int]bool{0: true, 2: true, 4: true, 5: true, 7: true, 9: true, 11: true}

// lowerNeighbour is the next note down in the scale of the key signature.
func lowerNeighbour(pitch, fifths int) int {
	shift := ((7*fifths)%12 + 12) % 12
	for p := pitch - 1; ; p-- {
		if cMajor[((p-shift)%12+12)%12] {
			return p
		}
	}
}

// upperNeighbour is the note a trill alternates with: the next note up in the scale
// of the key signature (fifths: the number of sharps, or minus the number of flats).
func upperNeighbour(pitch, fifths int) int {
	shift := ((7*fifths)%12 + 12) % 12
	for p := pitch + 1; ; p++ {
		if cMajor[((p-shift)%12+12)%12] {
			return p
		}
	}
}

func inBars(bars []int, bar int) bool { return contains(bars, bar) }

func clampVelocity(v, floor float64) int { return int(math.Max(floor, math.Min(115, v))) }

// perform plays a piece from its settings and returns the events in time order.
func perform(piece *Piece, s *Settings, plain bool) ([]Event, error) {
	order, secondPasses := playingOrder(piece.score, s.PlayRepeats)
	rh, rhMarks, err := readHand(piece, order, true)
	if err != nil {
		return nil, err
	}
	lh, lhMarks, err := readHand(piece, order, false)
	if err != nil {
		return nil, err
	}
	hands := [][]Note{rh, lh}
	marks := append(rhMarks, lhMarks...)
	sort.SliceStable(marks, func(i, j int) bool { return marks[i].Beat < marks[j].Beat })

	luck := chance{r: rand.New(rand.NewSource(s.Style.Seed)), plain: plain}
	bpm := piece.BPM // the built-in pieces and files with a tempo mark have their own
	if s.TempoBPM > 0 && (s.BeatTimes == nil || bpm == 0) {
		bpm = s.TempoBPM
	}
	if bpm == 0 {
		bpm = 100
	}
	beatsPerBar := piece.beatsPerBar() // of a full bar at the start
	bars := len(order)
	starts := barStarts(piece, order) // where each played bar starts, and the end
	totalBeats := starts[bars]
	barOf := func(beat float64) int { // the played bar a moment falls in
		if beat >= totalBeats {
			return bars + int(math.Floor((beat-totalBeats)/beatsPerBar))
		}
		bar := sort.SearchFloat64s(starts, beat) // the first bar starting at or after it
		if bar >= len(starts) || starts[bar] > beat {
			bar--
		}
		return max(bar, 0)
	}
	barStart := func(bar int) float64 {
		if bar <= bars {
			return starts[bar]
		}
		return totalBeats + float64(bar-bars)*beatsPerBar
	}
	barLength := func(bar int) float64 {
		if bar < bars {
			return starts[bar+1] - starts[bar]
		}
		return beatsPerBar
	}
	phraseBars := float64(s.Style.phraseBars())
	st := s.Style

	echo := !s.Style.Loudness
	if s.Style.Echo != nil {
		echo = *s.Style.Echo
	}
	gentleStart := s.GentleStart && !s.Style.Timing
	staccatoArt, lastBarArt, floor := 0.5, 1.6, 26.0
	if s.StaccatoArt != nil {
		staccatoArt = *s.StaccatoArt
	}
	if s.LastBarArt != nil {
		lastBarArt = *s.LastBarArt
	}
	if s.VelFloor != nil {
		floor = *s.VelFloor
	}
	handName := []string{"rh", "lh"}
	art := map[string]map[int]float64{"rh": {}, "lh": {}}
	for hand, list := range s.ArtBars {
		if art[hand] == nil {
			continue
		}
		for _, pair := range list {
			art[hand][int(pair[0])] = pair[1]
		}
	}
	sixteenths := map[string]map[int][]float64{"rh": {}, "lh": {}}
	for hand, byBar := range s.SixteenthVel {
		if sixteenths[hand] == nil {
			continue
		}
		for bar, offsets := range byBar {
			if n, err := strconv.Atoi(bar); err == nil {
				sixteenths[hand][n] = offsets
			}
		}
	}
	inSecondPass := func(bar int) bool {
		for _, p := range secondPasses {
			if p[0]-1 <= bar && bar <= p[1]-1 {
				return true
			}
		}
		return false
	}

	// ---- time: the moment (seconds) of any point in the piece (in beats) ----
	var timeOf func(beat float64) float64
	if s.BeatTimes != nil {
		bt := s.BeatTimes
		timeOf = func(beat float64) float64 {
			last := float64(len(bt) - 1)
			if beat >= last {
				return bt[len(bt)-1] + (beat-last)*(bt[len(bt)-1]-bt[len(bt)-2])
			}
			if beat <= 0 {
				return bt[0]
			}
			i := int(beat)
			return bt[i] + (bt[i+1]-bt[i])*(beat-float64(i))
		}
	} else { // no beat times given: a steady tempo with a little give at the phrase ends
		base := 60.0 / bpm
		beatLength := func(b float64) float64 {
			bar := barOf(b)
			pos := math.Mod(float64(bar), phraseBars) + (b-barStart(bar))/barLength(bar)
			f := 1.0 / (1.0 + 0.03*math.Sin(math.Pi*pos/phraseBars))
			if pos > phraseBars-1.5 {
				f *= 1.0 + 0.10*(pos-(phraseBars-1.5))/1.5
			}
			if gentleStart && b < 2*beatsPerBar {
				f *= 1.0 + 0.15*math.Pow(1-b/(2*beatsPerBar), 2)
			}
			if b > totalBeats-3 {
				f *= 1.0 + 0.35*(b-(totalBeats-3))/3
			}
			if bar < bars {
				f /= piece.tempoScale(order[bar]) // a tempo mark in the score
			}
			return base * f
		}
		const step = 0.125
		grid := []float64{0}
		for b := 0.0; b < totalBeats+4; b += step {
			grid = append(grid, grid[len(grid)-1]+beatLength(b)*step)
		}
		timeOf = func(beat float64) float64 {
			i := int(beat / step)
			if i < 0 {
				i = 0
			}
			if i > len(grid)-2 {
				i = len(grid) - 2
			}
			return grid[i] + (grid[i+1]-grid[i])*(beat/step-float64(i))
		}
	}
	if s.BeatWarp != nil { // push and pull inside each beat
		straight := timeOf
		timeOf = func(beat float64) float64 {
			index := int(math.Floor(beat))
			if index >= 0 && index < len(s.BeatWarp) {
				beat += s.BeatWarp[index] * math.Sin(math.Pi*(beat-float64(index)))
			}
			return straight(beat)
		}
	}
	if len(s.FermataHolds) > 0 { // a pause at each written fermata
		unpaused := timeOf
		timeOf = func(beat float64) float64 {
			t := unpaused(beat)
			for _, hold := range s.FermataHolds {
				if beat+1e-8 >= hold[0] {
					t += hold[1]
				}
			}
			return t
		}
	}

	markAt := func(beat float64) float64 { // the dynamic mark in force
		v := 0.0
		for _, m := range marks {
			if m.Beat <= beat+1e-6 {
				v = markLoudness[m.Name]
			}
		}
		return v
	}
	graceLength := 0.065
	if bpm < 60 {
		graceLength = 0.075
	}
	key := func(beat float64) float64 { return math.Round(beat*1e6) / 1e6 }
	extraTrill := map[[2]float64]bool{}
	for _, t := range s.ExtraTrills {
		extraTrill[[2]float64{t[0], key(t[1])}] = true
	}

	// ---- the notes ----
	var events []Event // always in pairs: key down, key up
	down := func(t float64, pitch, velocity int) {
		events = append(events, Event{Time: math.Max(0, t), Kind: 1, Pitch: pitch, Velocity: velocity})
	}
	up := func(t float64, pitch int) { events = append(events, Event{Time: t, Kind: 0, Pitch: pitch}) }

	for h, notes := range hands {
		melody := h == 0
		hand := handName[h]
		graces := map[float64][]int{} // the grace notes standing before each beat
		for i, n := range notes {
			if n.Grace {
				graces[key(n.Beat)] = append(graces[key(n.Beat)], i)
			}
		}
		for i, n := range notes {
			beat := n.Beat
			bar := barOf(beat)
			if n.Grace { // just before the beat; a group is played one after another
				group := graces[key(beat)]
				k := 0
				for k < len(group) && group[k] != i {
					k++
				}
				t0 := timeOf(beat) - float64(len(group)-k)*graceLength
				for _, p := range n.Pitches {
					velocity := 38.0
					if melody {
						velocity = 58
					}
					velocity += markAt(beat)
					if inBars(s.EvenGraceBars, bar) && s.BarVel != nil && bar < len(s.BarVel) {
						velocity += s.BarVel[bar]
					}
					down(t0, p, clampVelocity(velocity, floor))
					up(t0+graceLength, p)
				}
				continue
			}
			length := n.Length
			pos := math.Mod(float64(bar), phraseBars) / phraseBars
			onBeat := beat == barStart(bar) // the first beat of the bar
			var vel float64
			if melody { // the phrase rises and falls; it starts soft
				vel = value(st.MelodyVel, 60) + item(st.PhraseSwell, 0, 12)*math.Sin(math.Pi*pos)
				if onBeat {
					vel += item(st.BeatAccent, 0, 4)
				}
			} else { // the accompaniment: soft, lighter off the beat
				vel = value(st.AccompanimentVel, 40) + item(st.PhraseSwell, 1, 6)*math.Sin(math.Pi*pos)
				if onBeat {
					vel += item(st.BeatAccent, 1, 3)
				} else {
					vel += item(st.BeatAccent, 2, -4)
				}
			}
			if gentleStart && bar < 2 {
				vel *= 0.75 + 0.25*(beat/(2*beatsPerBar))
			}
			if echo && inSecondPass(bar) {
				vel += value(st.EchoVel, -10)
			}
			if melody {
				vel += markAt(beat)
			} else {
				vel += markAt(beat) * 0.7
			}
			if bar >= bars-1 { // a gentle last chord
				vel -= 4
			}
			if s.BarVel != nil && bar < len(s.BarVel) {
				vel += s.BarVel[bar]
			}
			handVel := s.LHBarVel
			if melody {
				handVel = s.RHBarVel
			} else {
				vel += s.Style.LHVel
			}
			if handVel != nil && bar < len(handVel) {
				vel += handVel[bar]
			}
			if offsets, ok := sixteenths[hand][bar]; ok && math.Abs(length-0.25) < 1e-6 {
				position := int(math.Round((beat - barStart(bar)) * 4))
				if position >= 0 && position < len(offsets) {
					vel += offsets[position]
				}
			}
			if !melody && len(s.LHTripletSwell) == 2 && math.Abs(length-1.0/3.0) < 1e-6 {
				first, last := s.LHTripletSwell[0], s.LHTripletSwell[1]
				tripletNote := float64(int(math.Round(beat*3)) % 3)
				vel += first + (last-first)*tripletNote/2
			}

			// how long the key is held, as a share of the written length
			share := st.touch("accompaniment", 0.78)
			switch {
			case length >= 2:
				share = st.touch("long", 0.92)
			case length <= 0.25:
				share = st.touch("short", 0.95)
			case melody:
				share = st.touch("melody", 0.82)
			}
			if n.Staccato && s.playsStaccatoDots() { // a staccato dot in the score
				share = 0.5
			}
			if s.StaccatoBars != nil && inBars(s.StaccatoBars[hand], bar) && length >= 0.5 && length < 2 && !n.Trill {
				share = math.Min(share, staccatoArt)
			}
			if a, ok := art[hand][bar]; ok && (length < 2 || s.ArtLongNotes) && !n.Trill {
				share = a
			}
			if bar >= bars-1 { // let the last note ring
				share = lastBarArt
			}
			on := timeOf(beat) + luck.gauss(value(st.TimingJitter, 0.007))
			if melody {
				on -= value(st.MelodyLead, 0.008)
			}
			off := timeOf(beat + length*share)
			next := beat + length
			if following := graces[key(next)]; len(following) > 0 && inBars(s.EvenGraceBars, barOf(next)) {
				off = math.Max(on+0.01, math.Min(off, timeOf(next)-float64(len(following))*graceLength))
			}

			trill := n.Trill
			if trill && s.TrillBars != nil {
				trill = inBars(s.TrillBars, bar)
			} else if trill && s.Style.Trills != "all" {
				second := inSecondPass(bar)
				trill = (s.Style.Trills == "repeat" && second) || (s.Style.Trills == "first" && !second)
			}
			if melody && extraTrill[[2]float64{float64(bar), key(beat - barStart(bar))}] {
				trill = true
			}
			if trill && len(n.Pitches) == 1 {
				// a short classical trill: one or two turns with the note above, then the note itself held
				main := n.Pitches[0]
				above := upperNeighbour(main, piece.Fifths)
				turns := luck.trillTurns()
				quick := luck.between(0.045, 0.06)
				t := on
				for j := 0; j < 2*turns; j++ {
					pitch := above
					if j%2 == 1 {
						pitch = main
					}
					d := quick * luck.between(0.9, 1.1)
					if j == 2*turns-1 {
						d = math.Max(quick, off-t)
					}
					softer := 0.0
					if j > 0 {
						softer = luck.between(3, 8)
					}
					down(t, pitch, clampVelocity(vel-softer+luck.gauss(2), floor))
					up(t+d*0.92, pitch)
					t += d
				}
				continue
			}
			if n.Ornament != "" && len(n.Pitches) == 1 && st.Ornaments != "none" {
				// a mordent or a turn: quick notes at the start, then the note itself held
				main := n.Pitches[0]
				above, below := upperNeighbour(main, piece.Fifths), lowerNeighbour(main, piece.Fifths)
				figure := map[string][]int{"mordent": {main, below}, "inverted-mordent": {main, above},
					"turn": {above, main, below}, "inverted-turn": {below, main, above}}[n.Ornament]
				quick := math.Min(0.07, (off-on)/float64(len(figure)+1))
				t := on
				for j, pitch := range append(figure, main) {
					d := quick
					if j == len(figure) {
						d = math.Max(quick, off-t)
					}
					softer := 0.0
					if j > 0 {
						softer = 4
					}
					down(t, pitch, clampVelocity(vel-softer+luck.gauss(2), floor))
					up(t+d*0.92, pitch)
					t += d
				}
				continue
			}
			for _, p := range n.Pitches {
				down(on, p, clampVelocity(vel+luck.gauss(value(st.VelJitter, 3)), floor))
				up(off, p)
			}
		}
	}

	if s.SeparateRepeated { // lift a key before the same key is struck again
		attacks := make([]int, 0, len(events)/2)
		for i := 0; i < len(events); i += 2 {
			attacks = append(attacks, i)
		}
		sort.SliceStable(attacks, func(a, b int) bool { return events[attacks[a]].Time > events[attacks[b]].Time })
		nextAttack := map[int]float64{}
		for _, i := range attacks {
			onset, pitch := events[i].Time, events[i].Pitch
			if following, ok := nextAttack[pitch]; ok && onset < following && following < events[i+1].Time {
				events[i+1].Time = following
			}
			nextAttack[pitch] = onset
		}
	}

	// ---- the pedal ----
	for _, bar := range s.PedalBars {
		lift := barLength(bar) - 0.20
		if inBars(s.LegatoPedalBars, bar) && inBars(s.PedalBars, bar+1) {
			lift = barLength(bar) + 0.02 // held over the barline, changed just after the next downbeat
		}
		start := barStart(bar)
		events = append(events,
			Event{Time: timeOf(start + 0.07), Pedal: true, Velocity: 127},
			Event{Time: timeOf(start + lift), Pedal: true, Velocity: 0})
	}
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].Time != events[j].Time {
			return events[i].Time < events[j].Time
		}
		return events[i].Kind < events[j].Kind
	})
	return events, nil
}
