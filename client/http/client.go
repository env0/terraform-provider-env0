package http

//go:generate mockgen -destination=client_mock.go -package=http . HttpClientInterface

import (
	"net/http"
	"reflect"
	"time"

	"github.com/env0/terraform-provider-env0/client/http/ratelimiter"
	"github.com/go-resty/resty/v2"
)

// DefaultRateLimitPause is how long the rate limiter holds back requests to a method + path after
// a 429 that carries no Retry-After header. The WAF counts per method + path, so every request to
// that path has to idle: retrying only the blocked request while its siblings keep firing is what
// turns a single 429 into thousands of blocked requests. The provider's 429 backoff starts
// from the same value, so the two can't drift apart.
const DefaultRateLimitPause = 5 * time.Second

type HttpClientInterface interface {
	Get(path string, params map[string]string, response any) error
	Post(path string, request any, response any) error
	Put(path string, request any, response any) error
	Delete(path string, params map[string]string) error
	Patch(path string, request any, response any) error
}

type HttpClient struct {
	ApiKey      string
	ApiSecret   string
	Endpoint    string
	client      *resty.Client
	rateLimiter ratelimiter.RateLimiter
}

type HttpClientConfig struct {
	ApiKey      string
	ApiSecret   string
	ApiEndpoint string
	UserAgent   string
	RestClient  *resty.Client
	RateLimiter ratelimiter.RateLimiter // Optional rate limiter to limit outgoing requests
}

func NewHttpClient(config HttpClientConfig) (*HttpClient, error) {
	restClient := config.RestClient.SetBaseURL(config.ApiEndpoint).SetHeader("User-Agent", config.UserAgent)

	if config.RateLimiter != nil {
		applyRateLimiter(restClient, config.RateLimiter)
	}

	httpClient := &HttpClient{
		ApiKey:      config.ApiKey,
		ApiSecret:   config.ApiSecret,
		client:      restClient,
		rateLimiter: config.RateLimiter,
	}

	return httpClient, nil
}

// RateLimited reports whether the rate limiter has held a request back for the total limit, which
// makes the rest of the run bound by the limit rather than by how fast the API answers.
func (client *HttpClient) RateLimited() bool {
	return client.rateLimiter != nil && client.rateLimiter.Throttled()
}

// applyRateLimiter wires the limiter into the resty middleware rather than into HttpClient's
// request builder, so that retried attempts count against the limit as well. Otherwise a run
// that starts getting 429s or 5xx answers sends the retries on top of the allowed rate.
//
// Requests are keyed by method + path, so a 429 pauses only the path that answered it.
//
// The hooks are appended to the resty client, so it must not be handed to NewHttpClient twice:
// a second call would register a second Wait and halve the effective rate.
func applyRateLimiter(client *resty.Client, rateLimiter ratelimiter.RateLimiter) {
	client.OnBeforeRequest(func(c *resty.Client, r *resty.Request) error {
		return rateLimiter.Wait(r.Context(), rateLimitKey(c, r.Method, r.URL))
	})

	client.OnAfterResponse(func(c *resty.Client, r *resty.Response) error {
		if r.StatusCode() != http.StatusTooManyRequests {
			return nil
		}

		pause, ok := ParseRetryAfter(r.Header().Get("Retry-After"))
		if !ok {
			pause = DefaultRateLimitPause
		}

		rateLimiter.Pause(rateLimitKey(c, r.Request.Method, r.Request.URL), pause)

		return nil
	})
}

func (client *HttpClient) request() *resty.Request {
	return client.client.R().SetBasicAuth(client.ApiKey, client.ApiSecret)
}

func (client *HttpClient) httpResult(response *resty.Response, err error) error {
	if err != nil {
		return err
	}

	if !response.IsSuccess() {
		return &FailedResponseError{res: response}
	}

	return nil
}

func (client *HttpClient) Post(path string, request any, response any) error {
	req := client.request().SetBody(request)
	if response != nil {
		req = req.SetResult(response)
	}

	result, err := req.Post(path)

	return client.httpResult(result, err)
}

func (client *HttpClient) Put(path string, request any, response any) error {
	req := client.request().SetBody(request)
	if response != nil {
		req = req.SetResult(response)
	}

	result, err := req.Put(path)

	return client.httpResult(result, err)
}

func (client *HttpClient) Get(path string, params map[string]string, response any) error {
	request := client.request().SetQueryParams(params)

	responseType := reflect.TypeOf(response)

	if responseType.Kind() == reflect.Pointer && responseType.Elem().Kind() == reflect.String {
		responseStrPtr := response.(*string)

		result, err := request.Get(path)
		if err == nil {
			*responseStrPtr = string(result.Body())
		}

		return client.httpResult(result, err)
	} else {
		return client.httpResult(request.SetResult(response).Get(path))
	}
}

func (client *HttpClient) Delete(path string, params map[string]string) error {
	result, err := client.request().SetQueryParams(params).Delete(path)

	return client.httpResult(result, err)
}

func (client *HttpClient) Patch(path string, request any, response any) error {
	result, err := client.request().
		SetBody(request).
		SetResult(response).
		Patch(path)

	return client.httpResult(result, err)
}
