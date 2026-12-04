package common

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

// GraphQLResponse represents a GraphQL API response
type GraphQLResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []GraphQLError  `json:"errors"`
}

// GraphQLError represents a GraphQL error
type GraphQLError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// FetcherFunction represents a function that fetches data
type FetcherFunction func(variables interface{}, token string) (*http.Response, error)

// GetPATCount returns the number of GitHub API tokens available
func GetPATCount() int {
	count := 0
	for i := 1; i <= 10; i++ {
		token := os.Getenv(fmt.Sprintf("GITHUB_TOKEN%d", i))
		if token != "" {
			count++
		}
	}
	return count
}

// GetPAT returns a PAT token by index (1-based)
func GetPAT(index int) string {
	return os.Getenv(fmt.Sprintf("GITHUB_TOKEN%d", index))
}

// Retryer tries to execute the fetcher function until it succeeds or max retries is reached
func Retryer(fetcher FetcherFunction, variables interface{}, retries int, maxRetries int, delay time.Duration) (*http.Response, error) {
	return RetryerContext(context.Background(), fetcher, variables, retries, maxRetries, delay)
}

// RetryerContext stops requests and retry delays when the caller cancels.
func RetryerContext(ctx context.Context, fetcher FetcherFunction, variables interface{}, retries int, maxRetries int, delay time.Duration) (*http.Response, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if maxRetries == 0 {
		maxRetries = GetPATCount()
	}
	if maxRetries == 0 {
		return nil, NewCustomError("No GitHub API tokens found", ErrorTypeNoTokens)
	}

	if retries >= maxRetries {
		return nil, NewCustomError(
			"Downtime due to GitHub API rate limiting",
			ErrorTypeMaxRetry,
		)
	}

	token := GetPAT(retries + 1)
	if token == "" {
		return nil, NewCustomError("No GitHub API tokens found", ErrorTypeNoTokens)
	}

	response, err := fetcher(variables, token)
	if err != nil {
		// Network/unexpected error → retry with delay
		if retries < maxRetries-1 {
			if err := waitForRetry(ctx, delay); err != nil {
				return nil, err
			}
			return RetryerContext(ctx, fetcher, variables, retries+1, maxRetries, delay)
		}
		return nil, err
	}

	// Check for rate limiting in GraphQL errors
	body, err := io.ReadAll(response.Body)
	if err != nil {
		response.Body.Close()
		return nil, err
	}
	response.Body.Close()

	rateLimited, userNotFound := graphQLRetryState(body)
	if userNotFound {
		return nil, NewCustomError("User not found", ErrorTypeNotFound)
	}
	if rateLimited || shouldRotateRESTToken(response.StatusCode, body) {
		if err := waitForRetry(ctx, delay); err != nil {
			return nil, err
		}
		return RetryerContext(ctx, fetcher, variables, retries+1, maxRetries, delay)
	}

	// Check for 404 (user not found)
	if response.StatusCode == 404 {
		return nil, NewCustomError("User not found", ErrorTypeNotFound)
	}

	// Create a new response reader for the body
	response.Body = io.NopCloser(strings.NewReader(string(body)))
	return response, nil
}

var rateLimitMessage = regexp.MustCompile(`(?i)rate limit`)

func graphQLRetryState(body []byte) (rateLimited, userNotFound bool) {
	var response GraphQLResponse
	if err := json.Unmarshal(body, &response); err != nil || len(response.Errors) == 0 {
		return false, false
	}
	first := response.Errors[0]
	return first.Type == "RATE_LIMITED" || rateLimitMessage.MatchString(first.Message),
		strings.Contains(strings.ToLower(first.Message), "could not resolve to a user")
}

func shouldRotateRESTToken(status int, body []byte) bool {
	if status != 401 && status != 403 {
		return false
	}
	message := string(body)
	return strings.Contains(message, "Bad credentials") || strings.Contains(message, "Sorry. Your account was suspended.")
}

func waitForRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
