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

// Style is the "style" part of a settings file: the general choices.
type Style struct {
	Echo     *bool   `json:"echo"`     // second passes softer
	Loudness bool    `json:"loudness"` // per-bar loudness is given (so no echo unless asked)
	Timing   bool    `json:"timing"`   // the time of every beat is given
	LHVel    float64 `json:"lh_vel"`   // the left hand louder (+) or softer (-)
	Trills   string  `json:"trills"`   // "all", "repeat", "first" or "none"
	Seed     int64   `json:"seed"`     // for the small random variations
}

// Settings is one performance's recipe, as saved in music/k265/midi/settings/.
type Settings struct {
	Piece       string    `json:"piece"`
	Reverb      string    `json:"reverb"`
	PeakDB      *float64  `json:"peak_db"`
	Style       Style     `json:"style"`
	PlayRepeats []bool    `json:"play_repeats"` // which repeats are played (all, when absent)
	BeatTimes   []float64 `json:"beat_times"`   // the moment of every beat, in seconds
	BarVel      []float64 `json:"bar_vel"`      // louder or softer, for every played bar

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

// upperNeighbour is the note a trill alternates with: the next note of the C major scale.
func upperNeighbour(pitch int) int {
	for p := pitch + 1; ; p++ {
		if cMajor[p%12] {
			return p
		}
	}
}

func inBars(bars []int, bar int) bool { return contains(bars, bar) }

func clampVelocity(v, floor float64) int { return int(math.Max(floor, math.Min(115, v))) }

// perform plays a piece from its settings and returns the events in time order.
func perform(piece *Piece, s *Settings, plain bool) ([]Event, error) {
	order, secondPasses := playingOrder(piece.Bars, s.PlayRepeats)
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
	beatsPerBar := float64(piece.BeatsPerBar)
	bars := len(order)
	totalBeats := float64(bars) * beatsPerBar
	const phraseBars = 8.0

	echo := !s.Style.Loudness
	if s.Style.Echo != nil {
		echo = *s.Style.Echo
	}
	gentleStart := piece.GentleStart && !s.Style.Timing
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
		base := 60.0 / piece.BPM
		beatLength := func(b float64) float64 {
			bar := math.Floor(b / beatsPerBar)
			pos := math.Mod(bar, phraseBars) + math.Mod(b, beatsPerBar)/beatsPerBar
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
	if piece.BPM < 60 {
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
			bar := int(math.Floor(beat / beatsPerBar))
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
			onBeat := math.Mod(beat, beatsPerBar) == 0
			var vel float64
			if melody { // the phrase rises and falls; it starts soft
				vel = 60 + 12*math.Sin(math.Pi*pos)
				if onBeat {
					vel += 4
				}
			} else { // the accompaniment: soft, lighter off the beat
				vel = 40 + 6*math.Sin(math.Pi*pos)
				if onBeat {
					vel += 3
				} else {
					vel -= 4
				}
			}
			if gentleStart && bar < 2 {
				vel *= 0.75 + 0.25*(beat/(2*beatsPerBar))
			}
			if echo && inSecondPass(bar) {
				vel -= 10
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
				position := int(math.Round((beat - float64(bar)*beatsPerBar) * 4))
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
			share := 0.78
			switch {
			case length >= 2:
				share = 0.92
			case length <= 0.25:
				share = 0.95
			case melody:
				share = 0.82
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
			on := timeOf(beat) + luck.gauss(0.007)
			if melody {
				on -= 0.008
			}
			off := timeOf(beat + length*share)
			next := beat + length
			if following := graces[key(next)]; len(following) > 0 && inBars(s.EvenGraceBars, int(math.Floor(next/beatsPerBar))) {
				off = math.Max(on+0.01, math.Min(off, timeOf(next)-float64(len(following))*graceLength))
			}

			trill := n.Trill
			if trill && s.TrillBars != nil {
				trill = inBars(s.TrillBars, bar)
			} else if trill && s.Style.Trills != "all" {
				second := inSecondPass(bar)
				trill = (s.Style.Trills == "repeat" && second) || (s.Style.Trills == "first" && !second)
			}
			if melody && extraTrill[[2]float64{float64(bar), key(beat - float64(bar)*beatsPerBar)}] {
				trill = true
			}
			if trill && len(n.Pitches) == 1 {
				// a short classical trill: one or two turns with the note above, then the note itself held
				main := n.Pitches[0]
				above := upperNeighbour(main)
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
			for _, p := range n.Pitches {
				down(on, p, clampVelocity(vel+luck.gauss(3), floor))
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
		lift := beatsPerBar - 0.20
		if inBars(s.LegatoPedalBars, bar) && inBars(s.PedalBars, bar+1) {
			lift = beatsPerBar + 0.02 // held over the barline, changed just after the next downbeat
		}
		start := float64(bar) * beatsPerBar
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
