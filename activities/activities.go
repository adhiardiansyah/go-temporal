package activities

import (
	"context"
	"io"
	"net/http"
	"time"
)

// HTTPActivity performs a simple HTTP call. Keep it idempotent and safe.
func HTTPActivity(ctx context.Context, data map[string]interface{}) (string, error) {
	url, _ := data["url"].(string)
	method, _ := data["method"].(string)
	if method == "" {
		method = "GET"
	}

	// Basic validation
	if url == "" {
		return "", nil
	}

	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return "", err
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return string(b), nil
}

// DelayActivity sleeps for given seconds (idempotent)
func DelayActivity(ctx context.Context, data map[string]interface{}) (bool, error) {
	secsFloat, ok := data["seconds"].(float64)
	if !ok {
		secsFloat = 1
	}
	d := time.Duration(secsFloat) * time.Second
	select {
	case <-time.After(d):
		return true, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}
