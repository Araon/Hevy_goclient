package client

import (
	"context"
	"time"

	"github.com/Ara0n/hevy-go-client/internal/gen"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

type BodyMeasurementsPage struct {
	Page             int                   `json:"page"`
	PageCount        int                   `json:"page_count"`
	BodyMeasurements []gen.BodyMeasurement `json:"body_measurements"`
}

func (c *Client) ListBodyMeasurements(ctx context.Context, page, pageSize int) (*BodyMeasurementsPage, error) {
	params := &gen.GetV1BodyMeasurementsParams{
		Page:     intPtr(page),
		PageSize: intPtr(pageSize),
	}
	resp, err := c.raw.GetV1BodyMeasurements(ctx, params)
	if err != nil {
		return nil, err
	}
	var payload BodyMeasurementsPage
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (c *Client) ListAllBodyMeasurements(ctx context.Context, pageSize int) ([]gen.BodyMeasurement, error) {
	if pageSize <= 0 {
		pageSize = 10
	}

	var all []gen.BodyMeasurement
	page := 1
	for {
		current, err := c.ListBodyMeasurements(ctx, page, pageSize)
		if err != nil {
			return nil, err
		}
		all = append(all, current.BodyMeasurements...)
		if current.PageCount == 0 || page >= current.PageCount {
			break
		}
		page++
	}
	return all, nil
}

func (c *Client) GetBodyMeasurement(ctx context.Context, date time.Time) (*gen.BodyMeasurement, error) {
	resp, err := c.raw.GetV1BodyMeasurementsDate(ctx, openapi_types.Date{Time: date}, nil)
	if err != nil {
		return nil, err
	}
	var payload gen.BodyMeasurement
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (c *Client) CreateBodyMeasurement(ctx context.Context, body gen.PostV1BodyMeasurementsJSONRequestBody) error {
	resp, err := c.raw.PostV1BodyMeasurements(ctx, nil, body)
	if err != nil {
		return err
	}
	return decodeResponse(resp, 200, nil)
}

func (c *Client) UpdateBodyMeasurement(ctx context.Context, date time.Time, body gen.PutV1BodyMeasurementsDateJSONRequestBody) error {
	resp, err := c.raw.PutV1BodyMeasurementsDate(ctx, openapi_types.Date{Time: date}, nil, body)
	if err != nil {
		return err
	}
	return decodeResponse(resp, 200, nil)
}
