package client

import (
	"context"

	"github.com/Ara0n/hevy-go-client/internal/gen"
)

type ExerciseTemplatesPage struct {
	Page              int                    `json:"page"`
	PageCount         int                    `json:"page_count"`
	ExerciseTemplates []gen.ExerciseTemplate `json:"exercise_templates"`
}

type CreateExerciseTemplateResponse struct {
	ID int `json:"id"`
}

func (c *Client) ListExerciseTemplates(ctx context.Context, page, pageSize int) (*ExerciseTemplatesPage, error) {
	params := &gen.GetV1ExerciseTemplatesParams{
		Page:     intPtr(page),
		PageSize: intPtr(pageSize),
	}
	resp, err := c.raw.GetV1ExerciseTemplates(ctx, params)
	if err != nil {
		return nil, err
	}
	var payload ExerciseTemplatesPage
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (c *Client) ListAllExerciseTemplates(ctx context.Context, pageSize int) ([]gen.ExerciseTemplate, error) {
	if pageSize <= 0 {
		pageSize = 100
	}
	var all []gen.ExerciseTemplate
	page := 1
	for {
		current, err := c.ListExerciseTemplates(ctx, page, pageSize)
		if err != nil {
			return nil, err
		}
		all = append(all, current.ExerciseTemplates...)
		if current.PageCount == 0 || page >= current.PageCount {
			break
		}
		page++
	}
	return all, nil
}

func (c *Client) GetExerciseTemplate(ctx context.Context, exerciseTemplateID string) (*gen.ExerciseTemplate, error) {
	resp, err := c.raw.GetV1ExerciseTemplatesExerciseTemplateId(ctx, exerciseTemplateID, nil)
	if err != nil {
		return nil, err
	}
	var payload gen.ExerciseTemplate
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (c *Client) CreateExerciseTemplate(ctx context.Context, body gen.PostV1ExerciseTemplatesJSONRequestBody) (*CreateExerciseTemplateResponse, error) {
	resp, err := c.raw.PostV1ExerciseTemplates(ctx, nil, body)
	if err != nil {
		return nil, err
	}
	var payload CreateExerciseTemplateResponse
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}
