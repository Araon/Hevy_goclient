package client

import (
	"context"

	"github.com/Ara0n/hevy-go-client/internal/gen"
)

type WorkoutsPage struct {
	Page      int           `json:"page"`
	PageCount int           `json:"page_count"`
	Workouts  []gen.Workout `json:"workouts"`
}

func (c *Client) ListWorkouts(ctx context.Context, page, pageSize int) (*WorkoutsPage, error) {
	params := &gen.GetV1WorkoutsParams{
		Page:     intPtr(page),
		PageSize: intPtr(pageSize),
	}
	resp, err := c.raw.GetV1Workouts(ctx, params)
	if err != nil {
		return nil, err
	}
	var payload WorkoutsPage
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (c *Client) ListAllWorkouts(ctx context.Context, pageSize int) ([]gen.Workout, error) {
	if pageSize <= 0 {
		pageSize = 10
	}

	var all []gen.Workout
	page := 1
	for {
		current, err := c.ListWorkouts(ctx, page, pageSize)
		if err != nil {
			return nil, err
		}
		all = append(all, current.Workouts...)
		if current.PageCount == 0 || page >= current.PageCount {
			break
		}
		page++
	}
	return all, nil
}

func (c *Client) GetWorkout(ctx context.Context, workoutID string) (*gen.Workout, error) {
	resp, err := c.raw.GetV1WorkoutsWorkoutId(ctx, workoutID, nil)
	if err != nil {
		return nil, err
	}
	var payload gen.Workout
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (c *Client) CreateWorkout(ctx context.Context, body gen.PostV1WorkoutsJSONRequestBody) (*gen.Workout, error) {
	resp, err := c.raw.PostV1Workouts(ctx, nil, body)
	if err != nil {
		return nil, err
	}
	var payload gen.Workout
	if err := decodeResponse(resp, 201, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (c *Client) UpdateWorkout(ctx context.Context, workoutID string, body gen.PutV1WorkoutsWorkoutIdJSONRequestBody) (*gen.Workout, error) {
	resp, err := c.raw.PutV1WorkoutsWorkoutId(ctx, workoutID, nil, body)
	if err != nil {
		return nil, err
	}
	var payload gen.Workout
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

type WorkoutCountResponse struct {
	WorkoutCount int `json:"workout_count"`
}

type ListWorkoutEventsOptions struct {
	Page     int
	PageSize int
	Since    string
}

func (c *Client) GetWorkoutCount(ctx context.Context) (int, error) {
	resp, err := c.raw.GetV1WorkoutsCount(ctx, nil)
	if err != nil {
		return 0, err
	}
	var payload WorkoutCountResponse
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return 0, err
	}
	return payload.WorkoutCount, nil
}

func (c *Client) ListWorkoutEvents(ctx context.Context, opts *ListWorkoutEventsOptions) (*gen.PaginatedWorkoutEvents, error) {
	params := &gen.GetV1WorkoutsEventsParams{}
	if opts != nil {
		if opts.Page > 0 {
			params.Page = intPtr(opts.Page)
		}
		if opts.PageSize > 0 {
			params.PageSize = intPtr(opts.PageSize)
		}
		if opts.Since != "" {
			params.Since = &opts.Since
		}
	}

	resp, err := c.raw.GetV1WorkoutsEvents(ctx, params)
	if err != nil {
		return nil, err
	}
	var payload gen.PaginatedWorkoutEvents
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}
