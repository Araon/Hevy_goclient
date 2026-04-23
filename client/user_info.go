package client

import (
	"context"

	"github.com/Ara0n/hevy-go-client/internal/gen"
)

func (c *Client) GetUserInfo(ctx context.Context) (*gen.UserInfo, error) {
	resp, err := c.raw.GetV1UserInfo(ctx, nil)
	if err != nil {
		return nil, err
	}

	var payload gen.UserInfoResponse
	if err := decodeResponse(resp, 200, &payload); err != nil {
		return nil, err
	}

	return payload.Data, nil
}
