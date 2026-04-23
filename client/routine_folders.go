package client

import (
	"context"

	"github.com/Ara0n/hevy-go-client/internal/gen"
)

type RoutineFoldersPage struct {
	Page           int                 `json:"page"`
	PageCount      int                 `json:"page_count"`
	RoutineFolders []gen.RoutineFolder `json:"routine_folders"`
}

func (c *Client) ListRoutineFolders(ctx context.Context, page, pageSize int) (*RoutineFoldersPage, error) {
	params := &gen.GetV1RoutineFoldersParams{
		Page:     intPtr(page),
		PageSize: intPtr(pageSize),
	}
	resp, err := c.raw.GetV1RoutineFolders(ctx, params)
	if err != nil {
		return nil, err
	}
	var payload RoutineFoldersPage
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (c *Client) ListAllRoutineFolders(ctx context.Context, pageSize int) ([]gen.RoutineFolder, error) {
	if pageSize <= 0 {
		pageSize = 10
	}

	var all []gen.RoutineFolder
	page := 1
	for {
		current, err := c.ListRoutineFolders(ctx, page, pageSize)
		if err != nil {
			return nil, err
		}
		all = append(all, current.RoutineFolders...)
		if current.PageCount == 0 || page >= current.PageCount {
			break
		}
		page++
	}
	return all, nil
}

func (c *Client) GetRoutineFolder(ctx context.Context, folderID string) (*gen.RoutineFolder, error) {
	resp, err := c.raw.GetV1RoutineFoldersFolderId(ctx, folderID, nil)
	if err != nil {
		return nil, err
	}
	var payload gen.RoutineFolder
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (c *Client) CreateRoutineFolder(ctx context.Context, body gen.PostV1RoutineFoldersJSONRequestBody) (*gen.RoutineFolder, error) {
	resp, err := c.raw.PostV1RoutineFolders(ctx, nil, body)
	if err != nil {
		return nil, err
	}
	var payload gen.RoutineFolder
	if err := decodeResponse(resp, 201, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}
