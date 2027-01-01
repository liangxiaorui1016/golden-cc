package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type FetchOptions struct {
	Method  string
	Headers map[string]string
	Body    string
}

var HTTPClient = &http.Client{}

var retryableStatus = map[int]bool{429: true, 500: true, 502: true, 503: true, 504: true}

const maxRetries = 2

var errRequestCanceled = errors.New("请求已取消")

type HTTPStatusError struct {
	Status int
	URL    string
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("HTTP %d：%s", e.Status, e.URL)
}

func retryable(err error) bool {
	var statusErr *HTTPStatusError
	if errors.As(err, &statusErr) {
		return retryableStatus[statusErr.Status]
	}
	return true
}

func wait(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func fetchOnce(ctx context.Context, method string, url string, options FetchOptions) (string, error) {
	var body io.Reader
	if options.Body != "" {
		body = strings.NewReader(options.Body)
	}
	request, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return "", err
	}
	request.Header.Set("Accept", "*/*")
	for key, value := range options.Headers {
		request.Header.Set(key, value)
	}
	response, err := HTTPClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return "", &HTTPStatusError{Status: response.StatusCode, URL: url}
	}
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func FetchText(ctx context.Context, url string, options FetchOptions) (string, error) {
	method := options.Method
	if method == "" {
		method = "GET"
	}
	last := ""
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if ctx.Err() != nil {
			return "", errRequestCanceled
		}
		text, err := fetchOnce(ctx, method, url, options)
		if err == nil {
			return text, nil
		}
		if ctx.Err() != nil {
			return "", err
		}
		last = err.Error()
		if !retryable(err) || attempt == maxRetries {
			return "", err
		}
		if !wait(ctx, time.Duration(600*(attempt+1))*time.Millisecond) {
			return "", errRequestCanceled
		}
	}
	return "", errors.New(last)
}

func FetchJSON(ctx context.Context, url string, options FetchOptions, out any) error {
	headers := map[string]string{"Accept": "application/json"}
	for key, value := range options.Headers {
		headers[key] = value
	}
	options.Headers = headers
	text, err := FetchText(ctx, url, options)
	if err != nil {
		return err
	}
	if err := json.Unmarshal([]byte(text), out); err != nil {
		return fmt.Errorf("响应不是合法 JSON：%s", url)
	}
	return nil
}
