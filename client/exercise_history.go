package client

import (
	"context"
	"time"

	"github.com/Ara0n/hevy-go-client/internal/gen"
)

type ExerciseHistoryOptions struct {
	StartDate *time.Time
	EndDate   *time.Time
}

type ExerciseHistoryResponse struct {
	ExerciseHistory []gen.ExerciseHistoryEntry `json:"exercise_history"`
}

func (c *Client) GetExerciseHistory(ctx context.Context, exerciseTemplateID string, opts *ExerciseHistoryOptions) ([]gen.ExerciseHistoryEntry, error) {
	params := &gen.GetV1ExerciseHistoryExerciseTemplateIdParams{}
	if opts != nil {
		params.StartDate = opts.StartDate
		params.EndDate = opts.EndDate
	}

	resp, err := c.raw.GetV1ExerciseHistoryExerciseTemplateId(ctx, exerciseTemplateID, params)
	if err != nil {
		return nil, err
	}
	var payload ExerciseHistoryResponse
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return payload.ExerciseHistory, nil
}
