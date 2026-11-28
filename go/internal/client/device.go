package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/smallbatch-apps/line-item/go/internal/config"
)

type DeviceCode struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

var ErrDeviceExpired = errors.New("the sign-in code expired; run line-item login again")

func StartDeviceLogin(ctx context.Context, server, clientName string) (DeviceCode, error) {
	var dc DeviceCode
	_, err := postJSON(ctx, server, "/v1/device/code", map[string]string{"client_name": clientName}, &dc)
	return dc, err
}

// AwaitDeviceLogin polls until the code is approved in the browser, then
// returns one token per org the person belongs to.
func AwaitDeviceLogin(ctx context.Context, server string, dc DeviceCode) ([]config.OrgToken, error) {
	deadline := time.Now().Add(time.Duration(dc.ExpiresIn) * time.Second)
	interval := time.Duration(max(dc.Interval, 1)) * time.Second
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}
		var out struct {
			Tokens []config.OrgToken `json:"tokens"`
			Error  string            `json:"error"`
		}
		status, err := postJSON(ctx, server, "/v1/device/token", map[string]string{"device_code": dc.DeviceCode}, &out)
		switch {
		case err != nil && status == 0:
			continue
		case out.Error == "authorization_pending":
			continue
		case out.Error == "expired_token":
			return nil, ErrDeviceExpired
		case status != http.StatusOK:
			return nil, fmt.Errorf("server returned %d %s", status, out.Error)
		default:
			return out.Tokens, nil
		}
	}
	return nil, ErrDeviceExpired
}

func postJSON(ctx context.Context, server, path string, body, out any) (int, error) {
	data, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimSuffix(server, "/")+path, bytes.NewReader(data))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	json.NewDecoder(resp.Body).Decode(out)
	return resp.StatusCode, nil
}
