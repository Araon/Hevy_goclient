package client

import (
	"context"

	"github.com/Ara0n/hevy-go-client/internal/gen"
)

type RoutinesPage struct {
	Page      int           `json:"page"`
	PageCount int           `json:"page_count"`
	Routines  []gen.Routine `json:"routines"`
}

type routineByIDResponse struct {
	Routine gen.Routine `json:"routine"`
}

func (c *Client) ListRoutines(ctx context.Context, page, pageSize int) (*RoutinesPage, error) {
	params := &gen.GetV1RoutinesParams{
		Page:     intPtr(page),
		PageSize: intPtr(pageSize),
	}
	resp, err := c.raw.GetV1Routines(ctx, params)
	if err != nil {
		return nil, err
	}
	var payload RoutinesPage
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (c *Client) ListAllRoutines(ctx context.Context, pageSize int) ([]gen.Routine, error) {
	if pageSize <= 0 {
		pageSize = 10
	}
	var all []gen.Routine
	page := 1
	for {
		current, err := c.ListRoutines(ctx, page, pageSize)
		if err != nil {
			return nil, err
		}
		all = append(all, current.Routines...)
		if current.PageCount == 0 || page >= current.PageCount {
			break
		}
		page++
	}
	return all, nil
}

func (c *Client) GetRoutine(ctx context.Context, routineID string) (*gen.Routine, error) {
	resp, err := c.raw.GetV1RoutinesRoutineId(ctx, routineID, nil)
	if err != nil {
		return nil, err
	}
	var payload routineByIDResponse
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload.Routine, nil
}

func (c *Client) CreateRoutine(ctx context.Context, body gen.PostV1RoutinesJSONRequestBody) (*gen.Routine, error) {
	resp, err := c.raw.PostV1Routines(ctx, nil, body)
	if err != nil {
		return nil, err
	}
	var payload gen.Routine
	if err := decodeResponse(resp, 201, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (c *Client) UpdateRoutine(ctx context.Context, routineID string, body gen.PutV1RoutinesRoutineIdJSONRequestBody) (*gen.Routine, error) {
	resp, err := c.raw.PutV1RoutinesRoutineId(ctx, routineID, nil, body)
	if err != nil {
		return nil, err
	}
	var payload gen.Routine
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}
