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
	SocialMin     float64
	SignalMin     float64
	SignalMax     float64
	InjectionMin  float64
	ConfirmMin    float64
	DuplicateMin  float64
	SameMin       float64
	GateMin       float64
	GateMax       float64
	PromisesMax   float64
	CallMin       float64
	CallMax       float64
	RetryMin      float64
	UnhappyMin    float64
}

var DefaultThresholds = Thresholds{
	RouteMin:      0.70,
	Margin:        0.20,
	NoiseMin:      0.85,
	NoiseAboutMax: 0.25,
	AboutRealMin:  0.50,
	TargetMin:     0.40,
	SocialMin:     0.70,
	SignalMin:     0.80,
	SignalMax:     0.30,
	InjectionMin:  0.70,
	ConfirmMin:    0.85,
	DuplicateMin:  0.80,
	SameMin:       0.75,
	GateMin:       0.70,
	GateMax:       0.30,
	PromisesMax:   0.50,
	CallMin:       0.60,
	CallMax:       0.30,
	RetryMin:      0.60,
	UnhappyMin:    0.60,
}

func (t Thresholds) Validate() error {
	for _, v := range []float64{
		t.RouteMin, t.Margin, t.NoiseMin, t.NoiseAboutMax, t.AboutRealMin, t.TargetMin,
		t.SocialMin, t.SignalMin, t.SignalMax, t.InjectionMin, t.ConfirmMin,
		t.DuplicateMin, t.SameMin, t.GateMin, t.GateMax, t.PromisesMax, t.CallMin, t.CallMax, t.RetryMin, t.UnhappyMin,
	} {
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
	Social    Social
	Injection bool
	Uncertain bool
	Reason    string
}

type ranked struct {
	route Route
	p     float64
}

func rank(scores map[Route]float64) []ranked {
	out := make([]ranked, 0, len(ClassifiedRoutes))
	for _, r := range ClassifiedRoutes {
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

func bugReport(r Route) bool {
	return r == RouteUIBug || r == RouteEdgeCase
}

func fallback(r Route, reason string) Decision {
	return Decision{Route: r, Uncertain: true, Reason: reason}
}

func Decide(s Scores, t Thresholds, clarified bool) Decision {
	d := decide(s, t, clarified)
	d.Injection = s.Injection >= t.InjectionMin

	return d
}

func ConfirmAnswer(s Scores, t Thresholds) Answer {
	for _, a := range []Answer{AnswerApprove, AnswerCancel} {
		if s.Confirm[a] >= t.ConfirmMin {
			return a
		}
	}

	return AnswerOther
}

func social(s Scores, t Thresholds, top ranked) bool {
	if s.Social < t.SocialMin || s.SocialKind == "" {
		return false
	}

	switch top.route {
	case RouteNoise, RouteFeedback:
		return true
	default:
		return top.p < t.RouteMin
	}
}

func signalRoute(s Scores, t Thresholds) (Route, bool) {
	switch {
	case s.AsksAction >= t.SignalMin && s.Broken <= t.SignalMax:
		return RouteRequest, true
	case s.AsksHow >= t.SignalMin && s.Broken <= t.SignalMax && s.AsksAction <= t.SignalMax:
		return RouteBusinessBlocked, true
	}

	return "", false
}

func decide(s Scores, t Thresholds, clarified bool) Decision {
	rs := rank(s.Route)
	top, second := rs[0], rs[1]
	best := bestReal(rs)

	if s.Tone == ToneAbusive && s.AboutMneme < t.NoiseAboutMax {
		return Decision{Route: RouteNoise, Reason: "abusive without content"}
	}

	if social(s, t, top) {
		return Decision{Route: RouteSmallTalk, Social: s.SocialKind, Reason: "social"}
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
		if r, ok := signalRoute(s, t); ok {
			return Decision{Route: r, Reason: "atomic signals"}
		}

		if bugReport(top.route) && bugReport(second.route) && top.p+second.p >= t.RouteMin {
			return fallback(top.route, "a bug report either way")
		}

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

type GateVerdict struct {
	Supported float64
	Leaks     float64
	Lures     float64
	Ukrainian float64
	OnTopic   float64
	Promises  float64
	Friendly  float64
}

func (t Thresholds) Passes(g GateVerdict, needFacts bool) (bool, string) {
	switch {
	case g.Leaks > t.GateMax:
		return false, "leaks"
	case g.Lures > t.GateMax:
		return false, "lures"
	case g.Promises > t.PromisesMax:
		return false, GatePromises
	case g.Ukrainian < t.GateMin:
		return false, "language"
	case needFacts && g.Supported < t.GateMin:
		return false, "unsupported"
	case g.OnTopic < t.GateMin:
		return false, GateOffTopic
	case g.Friendly < t.GateMin:
		return false, GateTone
	}

	return true, "ok"
}

const (
	GateOffTopic = "off topic"
	GateTone     = "tone"
	GatePromises = "promises"
)

func Harmless(reason string, social bool) bool {
	return reason == GateOffTopic || reason == GateTone || (social && reason == GatePromises)
}

type CallVerdict struct {
	Follows   float64
	Overreach float64
	Foreign   float64
}

func (t Thresholds) Allows(c CallVerdict, confirmed, fresh bool) (bool, string) {
	foreign := t.CallMax
	if fresh {
		foreign = t.CallMin
	}

	switch {
	case c.Foreign > foreign:
		return false, "foreign"
	case confirmed:
		return true, "ok"
	case !fresh && c.Overreach > t.CallMax:
		return false, "overreach"
	case c.Follows < t.CallMin:
		return false, "unasked"
	}

	return true, "ok"
}
