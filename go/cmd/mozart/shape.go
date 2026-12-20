package main

// Shape rules: a piece's settings file can shape it by sections and passes ("the first
// part, the second time: softer and legato") instead of bar by bar. This is the
// "passes" format of scripts/k265/lessons_render.py --shape, which the Thema's and
// Variation I's published settings were made with; the rules are kept in those files
// under "shape". Here a rule can also cover the whole piece (no section), and name
// bars by number with "bars" as well as "form_bars".

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
)

// ShapeRule is one entry of a shape's "passes": which played bars it covers, and what
// it does to them.
type ShapeRule struct {
	Section  int                   `json:"section"`   // repeated section, from 1; 0 or absent: the whole piece
	Pass     any                   `json:"pass"`      // 1 (first time), 2 (the repeat) or "all" (the default)
	FormBars []int                 `json:"form_bars"` // [first, last] bar number, as a listener counts them
	Bars     []int                 `json:"bars"`      // the same
	Vel      map[string][2]float64 `json:"vel"`       // per hand ("rh", "lh"): louder or softer, [at the start, at the end]
	Staccato []string              `json:"staccato"`  // hands that play staccato
	Art      map[string]float64    `json:"art"`       // per hand: how long keys are held, as a share of the written length
	Trills   *bool                 `json:"trills"`    // trills played (true) or not (false)
}

// Shape is a piece's "shape": its rules, and some single values.
type Shape struct {
	Passes        []ShapeRule    `json:"passes"`
	RulesOverride map[string]any `json:"rules_override"` // player rules changed for this piece
	StaccatoArt   *float64       `json:"staccato_art"`
	LastBarArt    *float64       `json:"last_bar_art"`
	VelFloor      *float64       `json:"vel_floor"`
}

// readShape reads a settings file's "shape", if it has one.
func readShape(raw map[string]any) (*Shape, error) {
	v, ok := raw["shape"]
	if !ok || v == nil {
		return nil, nil
	}
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	shape := &Shape{}
	if err := json.Unmarshal(data, shape); err != nil {
		return nil, fmt.Errorf("reading the shape: %w", err)
	}
	return shape, nil
}

// expandShape turns a shape into the bar-by-bar settings the performer uses:
// rh_bar_vel, lh_bar_vel, staccato_bars, art_bars and trill_bars, and copies its
// single values. It does what apply_shape in lessons_render.py does.
func expandShape(piece *Piece, s *Settings, shape *Shape) (map[string]any, error) {
	order, secondPasses := playingOrder(piece.score, s.PlayRepeats)
	bars := len(order)
	numbers := barNumbers(piece.score)
	secs := sections(piece.score)
	sectionOf := func(index int) int {
		for k, sec := range secs {
			end := sec.end
			if len(sec.e2) > 0 {
				end = sec.e2[len(sec.e2)-1]
			}
			if sec.start <= index && index <= end {
				return k + 1
			}
		}
		return 0
	}
	passOf := func(j int) int {
		for _, p := range secondPasses {
			if p[0]-1 <= j && j <= p[1]-1 {
				return 2
			}
		}
		return 1
	}

	rh, lh := make([]float64, bars), make([]float64, bars)
	staccato := map[string]map[int]bool{"rh": {}, "lh": {}}
	art := map[string]map[int]float64{"rh": {}, "lh": {}}
	var trills map[int]bool
	for n, rule := range shape.Passes {
		pass := "all"
		switch p := rule.Pass.(type) {
		case float64:
			pass = strconv.Itoa(int(p))
		case string:
			pass = p
		case nil:
		default:
			return nil, fmt.Errorf("shape rule %d: pass should be 1, 2 or \"all\"", n+1)
		}
		span := rule.FormBars
		if span == nil {
			span = rule.Bars
		}
		if span != nil && len(span) != 2 {
			return nil, fmt.Errorf("shape rule %d: bars should be [first, last]", n+1)
		}
		var covered []int
		for j, index := range order {
			if rule.Section > 0 && sectionOf(index) != rule.Section {
				continue
			}
			if pass != "all" && pass != strconv.Itoa(passOf(j)) {
				continue
			}
			if span != nil && (numbers[index] == 0 || numbers[index] < span[0] || numbers[index] > span[1]) {
				continue
			}
			covered = append(covered, j)
		}
		for hand, ramp := range rule.Vel {
			target := map[string][]float64{"rh": rh, "lh": lh}[hand]
			if target == nil {
				return nil, fmt.Errorf("shape rule %d: unknown hand %q (rh or lh)", n+1, hand)
			}
			for k, j := range covered {
				along := 0.0
				if len(covered) > 1 {
					along = float64(k) / float64(len(covered)-1)
				}
				target[j] += ramp[0] + (ramp[1]-ramp[0])*along
			}
		}
		for _, hand := range rule.Staccato {
			if staccato[hand] == nil {
				return nil, fmt.Errorf("shape rule %d: unknown hand %q (rh or lh)", n+1, hand)
			}
			for _, j := range covered {
				staccato[hand][j] = true
			}
		}
		for hand, a := range rule.Art {
			if art[hand] == nil {
				return nil, fmt.Errorf("shape rule %d: unknown hand %q (rh or lh)", n+1, hand)
			}
			for _, j := range covered {
				art[hand][j] = a
			}
		}
		if rule.Trills != nil {
			if trills == nil { // start from the player's trill rule
				trills = map[int]bool{}
				for j := range order {
					mode := s.Style.Trills
					if mode == "all" || mode == "" || mode == "repeat" && passOf(j) == 2 || mode == "first" && passOf(j) == 1 {
						trills[j] = true
					}
				}
			}
			for _, j := range covered {
				if *rule.Trills {
					trills[j] = true
				} else {
					delete(trills, j)
				}
			}
		}
	}

	sorted := func(set map[int]bool) []any {
		list := []int{}
		for j := range set {
			list = append(list, j)
		}
		sort.Ints(list)
		out := make([]any, len(list))
		for i, j := range list {
			out[i] = j
		}
		return out
	}
	out := map[string]any{
		"rh_bar_vel":    toAny(rh),
		"lh_bar_vel":    toAny(lh),
		"staccato_bars": map[string]any{"rh": sorted(staccato["rh"]), "lh": sorted(staccato["lh"])},
	}
	if trills != nil {
		out["trill_bars"] = sorted(trills)
	}
	if len(art["rh"]) > 0 || len(art["lh"]) > 0 {
		artBars := map[string]any{}
		for _, hand := range []string{"rh", "lh"} {
			list := []any{}
			for _, j := range sorted(map[int]bool(keys(art[hand]))) {
				list = append(list, []any{j, art[hand][j.(int)]})
			}
			artBars[hand] = list
		}
		out["art_bars"] = artBars
	}
	for key, v := range map[string]*float64{"staccato_art": shape.StaccatoArt, "last_bar_art": shape.LastBarArt, "vel_floor": shape.VelFloor} {
		if v != nil {
			out[key] = *v
		}
	}
	return out, nil
}

func keys(m map[int]float64) map[int]bool {
	set := map[int]bool{}
	for k := range m {
		set[k] = true
	}
	return set
}
