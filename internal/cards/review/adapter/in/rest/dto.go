package rest

import (
	"time"
	"uuid"

	"github.com/aretedu/mneme/internal/cards/content"
	"github.com/aretedu/mneme/internal/cards/review/domain"
	"github.com/aretedu/mneme/internal/cards/review/usecase"
)

type answerRequest struct {
	Grade string `json:"grade"`
}

type sessionAnswerRequest struct {
	CardID uuid.UUID `json:"cardId"`
	Grade  string    `json:"grade"`
}

type sessionResponse struct {
	Kind     string         `json:"kind"`
	Due      int            `json:"due"`
	New      int            `json:"new"`
	Repeats  int            `json:"repeats"`
	Reviewed int            `json:"reviewed"`
	Waiting  int            `json:"waiting"`
	CanUndo  bool           `json:"canUndo"`
	Cards    []itemResponse `json:"cards"`
}

type settingsRequest struct {
	Algorithm   string  `json:"algorithm"`
	RetireAfter int     `json:"retireAfter"`
	Retention   float64 `json:"retention"`
}

type settingsResponse struct {
	Algorithm   string   `json:"algorithm"`
	Effective   string   `json:"effective"`
	RetireAfter int      `json:"retireAfter"`
	Retention   float64  `json:"retention"`
	Custom      bool     `json:"custom"`
	Algorithms  []string `json:"algorithms"`
}

type stateResponse struct {
	CardID       uuid.UUID  `json:"cardId"`
	New          bool       `json:"new"`
	Ease         float64    `json:"ease"`
	IntervalDays int        `json:"intervalDays"`
	Repetitions  int        `json:"repetitions"`
	Lapses       int        `json:"lapses"`
	Stability    float64    `json:"stability"`
	Difficulty   float64    `json:"difficulty"`
	Streak       int        `json:"streak"`
	Reviews      int        `json:"reviews"`
	Retired      bool       `json:"retired"`
	DueAt        *time.Time `json:"dueAt"`
	ReviewedAt   *time.Time `json:"reviewedAt"`
	RetiredAt    *time.Time `json:"retiredAt"`
}

type itemResponse struct {
	ID      uuid.UUID        `json:"id"`
	DeckID  uuid.UUID        `json:"deckId"`
	Title   string           `json:"title"`
	Content string           `json:"content"`
	Front   content.Document `json:"front"`
	Back    content.Document `json:"back"`
	Image   *imageResponse   `json:"image"`
	State   stateResponse    `json:"state"`
}

type imageResponse struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type queueResponse struct {
	Due      int            `json:"due"`
	New      int            `json:"new"`
	NewTotal int            `json:"newTotal"`
	Retired  int            `json:"retired"`
	Cards    []itemResponse `json:"cards"`
}

type dayResponse struct {
	Date          string `json:"date"`
	Reviews       int    `json:"reviews"`
	Again         int    `json:"again"`
	NewCards      int    `json:"newCards"`
	MatureReviews int    `json:"matureReviews"`
	MatureAgain   int    `json:"matureAgain"`
}

type statsResponse struct {
	Today     dayResponse   `json:"today"`
	Retention *float64      `json:"retention"`
	Days      []dayResponse `json:"days"`
}

func toStateResponse(state domain.State) stateResponse {
	out := stateResponse{
		CardID:       state.CardID,
		New:          state.IsNew(),
		Ease:         state.Ease,
		IntervalDays: state.IntervalDays,
		Repetitions:  state.Repetitions,
		Lapses:       state.Lapses,
		Stability:    state.Stability,
		Difficulty:   state.Difficulty,
		Streak:       state.Streak,
		Reviews:      state.Reviews,
		Retired:      state.IsRetired(),
	}
	if !state.IsNew() {
		out.DueAt = &state.DueAt
		out.ReviewedAt = &state.ReviewedAt
	}

	if state.IsRetired() {
		out.RetiredAt = &state.RetiredAt
	}

	return out
}

func toSettingsResponse(s usecase.DeckSettings) settingsResponse {
	algorithms := make([]string, 0, len(domain.Algorithms)+1)

	algorithms = append(algorithms, string(domain.AlgorithmAuto))
	for _, a := range domain.Algorithms {
		algorithms = append(algorithms, string(a))
	}

	return settingsResponse{
		Algorithm:   string(s.Settings.Algorithm),
		Effective:   string(s.Effective),
		RetireAfter: s.Settings.RetireAfter,
		Retention:   s.Settings.Retention,
		Custom:      s.Custom,
		Algorithms:  algorithms,
	}
}

func toItems(items []usecase.Item) []itemResponse {
	cards := make([]itemResponse, 0, len(items))
	for _, item := range items {
		cards = append(cards, itemResponse{
			ID:      item.Card.ID,
			DeckID:  item.Card.DeckID,
			Title:   item.Card.Title,
			Content: item.Card.Content,
			Front:   item.Card.Front,
			Back:    item.Card.Back,
			Image:   toImageResponse(item.Card.Image),
			State:   toStateResponse(item.State),
		})
	}

	return cards
}

func toQueueResponse(queue usecase.Queue) queueResponse {
	return queueResponse{
		Due: queue.Due, New: queue.New, NewTotal: queue.NewTotal, Retired: queue.Retired, Cards: toItems(queue.Items),
	}
}

func toSessionResponse(v usecase.SessionView) sessionResponse {
	return sessionResponse{
		Kind: string(v.Kind), Due: v.Due, New: v.New, Repeats: v.Repeats, Reviewed: v.Reviewed, Waiting: v.Waiting,
		CanUndo: v.CanUndo, Cards: toItems(v.Items),
	}
}

func toDayResponse(day domain.DayStats) dayResponse {
	return dayResponse{
		Date:          day.Day.Format(time.DateOnly),
		Reviews:       day.Reviews,
		Again:         day.Again,
		NewCards:      day.NewCards,
		MatureReviews: day.MatureReviews,
		MatureAgain:   day.MatureAgain,
	}
}

func toStatsResponse(stats usecase.Stats) statsResponse {
	days := make([]dayResponse, 0, len(stats.Days))
	for _, day := range stats.Days {
		days = append(days, toDayResponse(day))
	}

	out := statsResponse{Today: toDayResponse(stats.Today), Days: days}
	if stats.HasRetention {
		retention := stats.Retention
		out.Retention = &retention
	}

	return out
}

func toImageResponse(image *usecase.CardImage) *imageResponse {
	if image == nil {
		return nil
	}

	return &imageResponse{URL: image.URL, Width: image.Width, Height: image.Height}
}
