package subscriptions

import (
	"encoding/json"
	"fmt"

	"github.com/huysamen/payfast-go/types"
)

func (c *Client) Fetch(token string) (subscription *types.Subscription, status int, err error) {
	body, status, err := c.get(PathCat(basePath, token, fetchPath), nil)
	if err != nil {
		return nil, status, err
	}

	rsp := new(types.Response)

	err = json.Unmarshal(body, rsp)
	if err != nil {
		return nil, status, err
	}

	if rsp.Code == 200 {
		data, ok := rsp.Data.Response.(map[string]any)
		if !ok {
			return nil, status, fmt.Errorf("unexpected fetch response: %v", rsp.Data.Response)
		}

		subscription = &types.Subscription{}
		subscription.Copy(data)

		return subscription, status, nil
	}

	return nil, status, nil
}
