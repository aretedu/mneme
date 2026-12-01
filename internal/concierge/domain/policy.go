package domain

import (
	"errors"
	"sort"
)

type Thresholds struct {
	RouteMin      float64
	Margin        float64
	NoiseMin      float64
	NoiseAboutMax float64
	AboutRealMin  float64
	TargetMin     float64
}

var DefaultThresholds = Thresholds{
	RouteMin:      0.70,
	Margin:        0.20,
	NoiseMin:      0.85,
	NoiseAboutMax: 0.25,
	AboutRealMin:  0.50,
	TargetMin:     0.40,
}

func (t Thresholds) Validate() error {
	for _, v := range []float64{t.RouteMin, t.Margin, t.NoiseMin, t.NoiseAboutMax, t.AboutRealMin, t.TargetMin} {
		if v < 0 || v > 1 {
			return errors.New("thresholds must be between 0 and 1")
		}
	}
	if t.NoiseAboutMax >= t.AboutRealMin {
		return errors.New("noise about max must be below about real min")
	}
	return nil
}

type Clarify string

const (
	ClarifyNone      Clarify = ""
	ClarifyBugOrTask Clarify = "bug_or_task"
	ClarifyTarget    Clarify = "target"
	ClarifyRequest   Clarify = "request"
	ClarifyGeneral   Clarify = "general"
)

type Decision struct {
	Route     Route
	Clarify   Clarify
	Uncertain bool
	Reason    string
}

type ranked struct {
	route Route
	p     float64
}

func rank(scores map[Route]float64) []ranked {
	out := make([]ranked, 0, len(Routes))
	for _, r := range Routes {
		out = append(out, ranked{route: r, p: scores[r]})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].p > out[j].p })
	return out
}

func bestReal(rs []ranked) ranked {
	for _, r := range rs {
		if r.route != RouteNoise {
			return r
		}
	}
	return rs[0]
}

func clarifyFor(a, b Route) Clarify {
	pair := map[Route]bool{a: true, b: true}
	switch {
	case pair[RouteUIBug] && pair[RouteBusinessBlocked]:
		return ClarifyBugOrTask
	case pair[RouteRequest] && pair[RouteBusinessBlocked]:
		return ClarifyRequest
	case (pair[RouteUIBug] || pair[RouteEdgeCase]) && (a == RouteNoise || b == RouteNoise):
		return ClarifyTarget
	}
	return ClarifyGeneral
}

func fallback(r Route, reason string) Decision {
	return Decision{Route: r, Uncertain: true, Reason: reason}
}

func Decide(s Scores, t Thresholds, clarified bool) Decision {
	rs := rank(s.Route)
	top, second := rs[0], rs[1]
	best := bestReal(rs)

	if s.Tone == ToneAbusive && s.AboutMneme < t.NoiseAboutMax {
		return Decision{Route: RouteNoise, Reason: "abusive without content"}
	}

	if top.route == RouteNoise {
		if top.p >= t.NoiseMin && s.AboutMneme < t.NoiseAboutMax {
			return Decision{Route: RouteNoise, Reason: "confident noise"}
		}
		if s.AboutMneme < t.AboutRealMin && !clarified {
			return Decision{Clarify: ClarifyGeneral, Reason: "weak noise"}
		}
		if s.AboutMneme < t.AboutRealMin {
			return Decision{Route: RouteNoise, Uncertain: true, Reason: "still unclear after a question"}
		}
		if !clarified {
			return Decision{Clarify: clarifyFor(best.route, RouteNoise), Reason: "noise but about mneme"}
		}
		return fallback(best.route, "about mneme after a question")
	}

	confident := top.p >= t.RouteMin && top.p-second.p >= t.Margin
	if !confident {
		if !clarified {
			return Decision{Clarify: clarifyFor(top.route, second.route), Reason: "low confidence"}
		}
		return fallback(top.route, "low confidence after a question")
	}

	if (top.route == RouteUIBug || top.route == RouteEdgeCase) && s.HasTarget < t.TargetMin && !clarified {
		return Decision{Clarify: ClarifyTarget, Reason: "no details"}
	}
	return Decision{Route: top.route, Reason: "confident"}
}
