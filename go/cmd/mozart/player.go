package main

// The player's rules, turned into a plan for one piece: the moment of every beat and
// the loudness of every bar. It does what plan() in scripts/k265/play.py does (rules by a
// bar's place in its phrase, bar 7 of 8, or by its number in the piece), and also allows
// bars that do not hold whole quarter notes (3/8, 9/8, an upbeat of an eighth).

import (
	"math"
	"strconv"
	"strings"
)

// barNumbers numbers the written bars as a listener counts them: 1, 2, 3 ..., with a
// second ending sharing the number of the first. Bars after the last repeated section
// (a coda) get 0.
func barNumbers(bars []scoreBar) []int {
	numbers := make([]int, len(bars))
	secs := sections(bars)
	shares := map[int]int{} // a second-ending bar -> the first-ending bar it stands for
	last := len(bars) - 1
	if len(secs) > 0 {
		last = 0
		for _, s := range secs {
			for k, j := range s.e2 {
				if len(s.e1) > 0 {
					shares[j] = s.e1[min(k, len(s.e1)-1)]
				} else {
					shares[j] = -1
				}
			}
			end := s.end
			if len(s.e2) > 0 {
				end = s.e2[len(s.e2)-1]
			}
			last = max(last, end)
		}
	}
	n := 0
	for i := range bars {
		if i > last {
			break
		}
		if bars[i].has("pickup") { // an upbeat is not counted
			continue
		}
		if first, ok := shares[i]; ok {
			if first >= 0 {
				numbers[i] = numbers[first]
			}
			continue
		}
		n++
		numbers[i] = n
	}
	return numbers
}

// usesRules says whether the style has timing rules to plan from.
func (st Style) usesRules() bool {
	return st.TempoFactor > 0 || st.MidPhrasePush != 0 || st.FirstBar > 0 || st.PenultimateBar > 0 ||
		st.Ritardando != nil || st.FinalStretch != nil || st.SlowBars != nil || st.SlowBarsInPhrase != nil
}

// plan works out, from the style's rules, the moment of every beat of the piece (and
// one more, the end), the loudness offset of every played bar, and the tempo.
func plan(piece *Piece, s *Settings) (beatTimes, barVel []float64, bpm float64, err error) {
	st := s.Style
	order, _ := playingOrder(piece.score, s.PlayRepeats)
	numbers := barNumbers(piece.score)
	bars := len(order)
	starts := barStarts(piece, order)
	phrase := st.phraseBars()

	bpm = s.TempoBPM // a settings file's tempo is final
	if bpm == 0 {
		if bpm = piece.BPM; bpm == 0 {
			bpm = 100
		}
		skip := false
		for _, name := range st.TempoFactorSkip {
			skip = skip || name == piece.Name || strings.HasSuffix(piece.Name, "_"+name)
		}
		if st.TempoFactor > 0 && !skip {
			bpm *= st.TempoFactor
		}
	}
	base := 60 / bpm
	or := func(v, otherwise float64) float64 {
		if v > 0 {
			return v
		}
		return otherwise
	}

	// The moment of every quarter note, one after another. Each quarter takes its
	// length from the bar it starts in; bars need not hold whole quarters (3/8, 9/8,
	// an upbeat of an eighth).
	type barRule struct{ place, factor float64 }
	rules := make([]barRule, bars)
	for j := 0; j < bars; j++ {
		number := numbers[order[j]]
		place := order[j] % phrase // place in the phrase, from 0
		factor := 1.0
		if number > 0 {
			place = (number - 1) % phrase
			if v, ok := st.SlowBars[strconv.Itoa(number)]; ok {
				factor = v
			} else if v, ok := st.SlowBarsInPhrase[strconv.Itoa(place+1)]; ok {
				factor = v
			}
		}
		if j == 0 {
			factor *= or(st.FirstBar, 1)
		}
		if j == bars-2 {
			factor = math.Max(factor, or(st.PenultimateBar, 1))
		}
		rules[j] = barRule{float64(place), factor}
	}
	lastStart := 0.0
	if bars > 0 {
		lastStart = starts[bars-1]
	}
	beatTimes = []float64{0}
	j := 0
	for q := 0.0; q < lastStart-1e-9; q++ { // every quarter that starts before the last bar
		for j+1 < bars && starts[j+1] <= q+1e-9 {
			j++
		}
		beats := starts[j+1] - starts[j] // the bar's length in quarters
		if beats <= 0 {
			beats = 1
		}
		k := q - starts[j] // how far into the bar this quarter starts
		pos := rules[j].place + k/beats
		slowing := 1.0
		if r := st.Ritardando; r != nil && r.Bars > 0 && j >= bars-1-r.Bars {
			slowing = 1 + (r.To-1)*(float64(j-(bars-1-r.Bars))+(k+1)/beats)/float64(r.Bars)
		}
		length := base * rules[j].factor * slowing / (1 + st.MidPhrasePush*math.Sin(math.Pi*pos/float64(phrase))) / piece.tempoScale(order[j])
		beatTimes = append(beatTimes, beatTimes[len(beatTimes)-1]+length)
	}
	// the last bar: its inner quarters, then its end, held like a fermata
	last := base
	if n := len(beatTimes); n >= 2 {
		last = beatTimes[n-1] - beatTimes[n-2]
	}
	remaining := int(math.Ceil(starts[bars] - float64(len(beatTimes)-1) - 1e-9)) // quarters still to place
	remaining = max(remaining, 1)
	inner, whole, extra := item(st.FinalStretch, 0, 1), item(st.FinalStretch, 1, float64(remaining)), item(st.FinalStretch, 2, 0)
	start := beatTimes[len(beatTimes)-1]
	for k := 0; k < remaining-1; k++ {
		beatTimes = append(beatTimes, start+last*inner*float64(k+1))
	}
	beatTimes = append(beatTimes, start+whole*last+extra)

	barVel = make([]float64, bars)
	for j, index := range order {
		if number := numbers[index]; number > 0 {
			if v, ok := st.BarVel[strconv.Itoa(number)]; ok {
				barVel[j] = v
			} else if v, ok := st.BarVelInPhrase[strconv.Itoa((number-1)%phrase+1)]; ok {
				barVel[j] = v
			}
		}
	}
	return beatTimes, barVel, bpm, nil
}
