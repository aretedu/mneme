package domain_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aretedu/mneme-assistant/internal/concierge/domain"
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
			s:         scores(map[domain.Route]float64{domain.RouteEdgeCase: 0.5, domain.RouteUIBug: 0.4}, domain.ToneNeutral, 0.9, 0.6),
			clarified: true,
			want:      domain.Decision{Route: domain.RouteEdgeCase, Uncertain: true, Reason: "low confidence after a question"},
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
