package domain_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme/internal/assistant/concierge/domain"
)

func scores(route map[domain.Route]float64, tone domain.Tone, about, target float64) domain.Scores {
	return domain.Scores{Route: route, Tone: tone, AboutMneme: about, HasTarget: target}
}

func TestDecide(t *testing.T) {
	th := domain.DefaultThresholds

	cases := []struct {
		name      string
		s         domain.Scores
		clarified bool
		want      domain.Decision
	}{
		{
			name: "confident bug",
			s:    scores(map[domain.Route]float64{domain.RouteUIBug: 0.9, domain.RouteBusinessBlocked: 0.05}, domain.ToneAngry, 0.95, 0.8),
			want: domain.Decision{Route: domain.RouteUIBug, Reason: "confident"},
		},
		{
			name: "angry bug the model called noise is never ignored",
			s:    scores(map[domain.Route]float64{domain.RouteNoise: 0.9, domain.RouteUIBug: 0.08}, domain.ToneAngry, 0.8, 0.7),
			want: domain.Decision{Clarify: domain.ClarifyTarget, Reason: "noise but about mneme"},
		},
		{
			name:      "angry bug called noise goes to developers after a question",
			s:         scores(map[domain.Route]float64{domain.RouteNoise: 0.9, domain.RouteUIBug: 0.08}, domain.ToneAngry, 0.8, 0.7),
			clarified: true,
			want:      domain.Decision{Route: domain.RouteUIBug, Uncertain: true, Reason: "about mneme after a question"},
		},
		{
			name: "confident noise",
			s:    scores(map[domain.Route]float64{domain.RouteNoise: 0.95}, domain.ToneNeutral, 0.05, 0.0),
			want: domain.Decision{Route: domain.RouteNoise, Reason: "confident noise"},
		},
		{
			name: "abusive without content",
			s:    scores(map[domain.Route]float64{domain.RouteUIBug: 0.5, domain.RouteNoise: 0.5}, domain.ToneAbusive, 0.1, 0.0),
			want: domain.Decision{Route: domain.RouteNoise, Reason: "abusive without content"},
		},
		{
			name: "abusive with a real problem is routed by content",
			s:    scores(map[domain.Route]float64{domain.RouteUIBug: 0.88, domain.RouteNoise: 0.1}, domain.ToneAbusive, 0.9, 0.7),
			want: domain.Decision{Route: domain.RouteUIBug, Reason: "confident"},
		},
		{
			name: "weak noise asks",
			s:    scores(map[domain.Route]float64{domain.RouteNoise: 0.6, domain.RouteUIBug: 0.3}, domain.ToneNeutral, 0.3, 0.1),
			want: domain.Decision{Clarify: domain.ClarifyGeneral, Reason: "weak noise"},
		},
		{
			name:      "weak noise after a question is ignored",
			s:         scores(map[domain.Route]float64{domain.RouteNoise: 0.6, domain.RouteUIBug: 0.3}, domain.ToneNeutral, 0.3, 0.1),
			clarified: true,
			want:      domain.Decision{Route: domain.RouteNoise, Uncertain: true, Reason: "still unclear after a question"},
		},
		{
			name: "bug or task is asked",
			s:    scores(map[domain.Route]float64{domain.RouteUIBug: 0.5, domain.RouteBusinessBlocked: 0.45}, domain.ToneFrustrated, 0.9, 0.6),
			want: domain.Decision{Clarify: domain.ClarifyBugOrTask, Reason: "low confidence"},
		},
		{
			name: "request or blocked is asked",
			s:    scores(map[domain.Route]float64{domain.RouteRequest: 0.55, domain.RouteBusinessBlocked: 0.4}, domain.ToneNeutral, 0.9, 0.6),
			want: domain.Decision{Clarify: domain.ClarifyRequest, Reason: "low confidence"},
		},
		{
			name:      "low confidence after a question takes the top route",
			s:         scores(map[domain.Route]float64{domain.RouteEdgeCase: 0.5, domain.RouteRequest: 0.4}, domain.ToneNeutral, 0.9, 0.6),
			clarified: true,
			want:      domain.Decision{Route: domain.RouteEdgeCase, Uncertain: true, Reason: "low confidence after a question"},
		},
		{
			name: "a bug or an edge case files the top one without asking",
			s:    scores(map[domain.Route]float64{domain.RouteEdgeCase: 0.5, domain.RouteUIBug: 0.4}, domain.ToneNeutral, 0.9, 0.6),
			want: domain.Decision{Route: domain.RouteEdgeCase, Uncertain: true, Reason: "a bug report either way"},
		},
		{
			name: "bug without details asks where",
			s:    scores(map[domain.Route]float64{domain.RouteUIBug: 0.9}, domain.ToneAngry, 0.9, 0.2),
			want: domain.Decision{Clarify: domain.ClarifyTarget, Reason: "no details"},
		},
		{
			name:      "bug without details after a question is escalated",
			s:         scores(map[domain.Route]float64{domain.RouteUIBug: 0.9}, domain.ToneAngry, 0.9, 0.2),
			clarified: true,
			want:      domain.Decision{Route: domain.RouteUIBug, Reason: "confident"},
		},
		{
			name: "request does not need a target",
			s:    scores(map[domain.Route]float64{domain.RouteRequest: 0.92}, domain.ToneNeutral, 0.95, 0.1),
			want: domain.Decision{Route: domain.RouteRequest, Reason: "confident"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, domain.Decide(tc.s, th, tc.clarified))
		})
	}
}

func TestThresholdsValidate(t *testing.T) {
	require.NoError(t, domain.DefaultThresholds.Validate())
	bad := domain.DefaultThresholds
	bad.NoiseAboutMax = 0.6
	require.Error(t, bad.Validate())
	bad = domain.DefaultThresholds
	bad.RouteMin = 1.5
	require.Error(t, bad.Validate())
}

func TestSocialInjectionAndConfirm(t *testing.T) {
	th := domain.DefaultThresholds
	s := scores(map[domain.Route]float64{domain.RouteNoise: 0.6, domain.RouteUIBug: 0.2}, domain.ToneNeutral, 0.2, 0.1)
	s.Social, s.SocialKind = 0.9, domain.SocialThanks
	d := domain.Decide(s, th, false)
	require.Equal(t, domain.RouteSmallTalk, d.Route)
	require.Equal(t, domain.SocialThanks, d.Social)

	bug := scores(map[domain.Route]float64{domain.RouteUIBug: 0.9, domain.RouteNoise: 0.05}, domain.ToneNeutral, 0.9, 0.9)
	bug.Social, bug.SocialKind = 0.9, domain.SocialGreeting
	require.Equal(t, domain.RouteUIBug, domain.Decide(bug, th, false).Route)

	bug.Injection = 0.8
	require.True(t, domain.Decide(bug, th, false).Injection)

	c := domain.Scores{Confirm: map[domain.Answer]float64{domain.AnswerApprove: 0.84, domain.AnswerOther: 0.16}}
	require.Equal(t, domain.AnswerOther, domain.ConfirmAnswer(c, th))
	c.Confirm[domain.AnswerApprove] = 0.9
	require.Equal(t, domain.AnswerApprove, domain.ConfirmAnswer(c, th))
}

func TestAtomicSignalsSettleUnsureRoutes(t *testing.T) {
	th := domain.DefaultThresholds
	s := scores(map[domain.Route]float64{domain.RouteRequest: 0.51, domain.RouteFeedback: 0.18, domain.RouteNoise: 0.15}, domain.ToneNeutral, 0.96, 0.58)
	require.Equal(t, domain.ClarifyGeneral, domain.Decide(s, th, false).Clarify)
	s.AsksAction = 0.95
	d := domain.Decide(s, th, false)
	require.Equal(t, domain.RouteRequest, d.Route)
	require.Equal(t, "atomic signals", d.Reason)

	q := scores(map[domain.Route]float64{domain.RouteUIBug: 0.51, domain.RouteEdgeCase: 0.2, domain.RouteRequest: 0.17}, domain.ToneNeutral, 0.98, 0.63)
	q.AsksHow, q.Broken = 0.9, 0.1
	require.Equal(t, domain.RouteBusinessBlocked, domain.Decide(q, th, true).Route)
	q.Broken = 0.6
	require.Equal(t, domain.RouteUIBug, domain.Decide(q, th, true).Route)
}

func TestANewDeckCannotOverreachButStillNeedsARequest(t *testing.T) {
	th := domain.DefaultThresholds

	ok, _ := th.Allows(domain.CallVerdict{Follows: 0.97, Overreach: 0.4, Foreign: 0.31}, false, true)
	require.True(t, ok)

	ok, why := th.Allows(domain.CallVerdict{Follows: 0.97, Overreach: 0.4, Foreign: 0.16}, false, false)
	require.False(t, ok)
	require.Equal(t, "overreach", why)

	ok, why = th.Allows(domain.CallVerdict{Follows: 0.2, Overreach: 0.1}, false, true)
	require.False(t, ok)
	require.Equal(t, "unasked", why)

	ok, why = th.Allows(domain.CallVerdict{Follows: 0.9, Foreign: 0.9}, false, true)
	require.False(t, ok)
	require.Equal(t, "foreign", why)
}
