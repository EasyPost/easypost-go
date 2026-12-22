package easypost

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/google/uuid"
)

func (c *ClientTests) TestCreateClient() {
	require := c.Require()

	client := New("")

	_, err := client.ListAddresses(
		&ListOptions{
			PageSize: c.fixture.pageSize(),
		},
	)
	require.Error(err) // Throw an error when no API key present
}

func (c *ClientTests) TestHTTPClientNotMutated() {
	assert, require := c.Assert(), c.Require()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	baseURL, err := url.Parse(server.URL + "/v2/")
	require.NoError(err)

	defaultClientTimeout := http.DefaultClient.Timeout
	client := New("key")
	client.BaseURL = baseURL
	_, err = client.ListAddresses(&ListOptions{})
	require.NoError(err)
	assert.Equal(defaultClientTimeout, http.DefaultClient.Timeout)

	httpClient := &http.Client{Timeout: 5 * time.Second}
	client.Client = httpClient
	_, err = client.ListAddresses(&ListOptions{})
	require.NoError(err)
	assert.Equal(5*time.Second, httpClient.Timeout)
}

func (c *ClientTests) TestHooks() {
	assert, require := c.Assert(), c.Require()

	client := c.testClient()

	requestHookCalled := false
	responseHookCalled := false

	var pairID uuid.UUID

	client.Hooks.AddRequestEventSubscriber(
		RequestHookEventSubscriber{
			Callback: func(ctx context.Context, event RequestHookEvent) error {
				assert.Equal("GET", event.Method)
				assert.Equal("https://api.easypost.com/v2/addresses?page_size=5", event.URL.String())
				pairID = event.ID
				requestHookCalled = true
				return nil
			},
			HookEventSubscriber: HookEventSubscriber{
				ID: "hook_1",
			},
		})
	client.Hooks.AddResponseEventSubscriber(
		ResponseHookEventSubscriber{
			Callback: func(ctx context.Context, event ResponseHookEvent) error {
				assert.Equal(200, event.HTTPStatus)
				assert.Equal("GET", event.Method)
				assert.Equal(pairID, event.ID)
				responseHookCalled = true
				return nil
			},
			HookEventSubscriber: HookEventSubscriber{
				ID: "hook_2",
			},
		})

	// verify that the hooks were added
	assert.Equal(1, len(client.Hooks.RequestHookEventSubscriptions))
	assert.Equal(1, len(client.Hooks.ResponseHookEventSubscriptions))

	// fire off a request
	_, err := client.ListAddresses(
		&ListOptions{
			PageSize: c.fixture.pageSize(),
		},
	)
	require.NoError(err)

	// verify that the hooks were called
	assert.True(requestHookCalled)
	assert.True(responseHookCalled)
}

func (c *ClientTests) TestMultipleHooks() {
	assert, require := c.Assert(), c.Require()

	client := c.testClient()

	requestHook1Called := false
	requestHook2Called := false

	client.Hooks.AddRequestEventSubscriber(
		RequestHookEventSubscriber{
			Callback: func(ctx context.Context, event RequestHookEvent) error {
				requestHook1Called = true
				return nil
			},
			HookEventSubscriber: HookEventSubscriber{
				ID: "hook_1",
			},
		})
	client.Hooks.AddRequestEventSubscriber(
		RequestHookEventSubscriber{
			Callback: func(ctx context.Context, event RequestHookEvent) error {
				requestHook2Called = true
				return nil
			},
			HookEventSubscriber: HookEventSubscriber{
				ID: "hook_2",
			},
		})

	// verify that the hooks were added
	assert.Equal(2, len(client.Hooks.RequestHookEventSubscriptions))

	// fire off a request
	_, err := client.ListAddresses(
		&ListOptions{
			PageSize: c.fixture.pageSize(),
		},
	)
	require.NoError(err)

	// verify that the hooks were called
	assert.True(requestHook1Called)
	assert.True(requestHook2Called)
}

func (c *ClientTests) TestHooksUnsubscribing() {
	assert, require := c.Assert(), c.Require()

	client := c.testClient()

	requestCallbackCallCount := 0
	hookName := "hook_1"

	subscriber := RequestHookEventSubscriber{
		Callback: func(ctx context.Context, event RequestHookEvent) error {
			requestCallbackCallCount++
			return nil
		},
		HookEventSubscriber: HookEventSubscriber{
			ID: hookName,
		},
	}

	client.Hooks.AddRequestEventSubscriber(subscriber)

	// verify that the hook was added
	assert.Equal(1, len(client.Hooks.RequestHookEventSubscriptions))

	// fire off a request
	_, err := client.ListAddresses(
		&ListOptions{
			PageSize: c.fixture.pageSize(),
		},
	)
	require.NoError(err)

	// verify that the hook was called
	assert.Equal(1, requestCallbackCallCount)

	// unsubscribe the hook
	client.Hooks.RemoveRequestEventSubscriber(subscriber)

	// fire off a request
	// fire off a request
	_, err = client.ListAddresses(
		&ListOptions{
			PageSize: c.fixture.pageSize(),
		},
	)
	require.NoError(err)

	// verify that the hook was not called again
	assert.Equal(1, requestCallbackCallCount)
}

func (c *ClientTests) TestClientMakeAPICall() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	response, err := client.MakeAPICall("GET", "addresses", map[string]interface{}{"page_size": 1})
	require.NoError(err)

	addresses := response["addresses"].([]interface{})
	assert.Equal(1, len(addresses))
	firstAddress := addresses[0].(map[string]interface{})
	assert.Equal("Address", firstAddress["object"])
}

func (c *ClientTests) TestInvalidQueryParameters() {
	assert, require := c.Assert(), c.Require()

	requested := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requested = true
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	baseURL, err := url.Parse(server.URL + "/v2/")
	require.NoError(err)

	client := New("key")
	client.BaseURL = baseURL
	err = client.do(context.Background(), http.MethodGet, "addresses", map[string]string{"page_size": "1"}, nil)
	require.Error(err)
	assert.False(requested)
}

func (c *ClientTests) TestMockRequestInvalidRegex() {
	assert, require := c.Assert(), c.Require()

	client := c.MockClient([]MockRequest{
		{
			MatchRule: MockRequestMatchRule{
				Method:          "GET",
				URLRegexPattern: "v2\\/addresses(",
			},
			ResponseInfo: MockRequestResponseInfo{
				StatusCode: 200,
				Body:       `{}`,
			},
		},
	})

	_, err := client.ListAddresses(&ListOptions{})
	require.Error(err)
	assert.Contains(err.Error(), "error parsing regexp")
}

func TestHooksReadingBodiesDoNotConsumeThem(t *testing.T) {
	var sent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		sent = string(body)
		_, _ = w.Write([]byte(`{"id":"adr_123"}`))
	}))
	defer server.Close()

	baseURL, err := url.Parse(server.URL + "/v2/")
	require.NoError(t, err)
	client := &Client{APIKey: "key", BaseURL: baseURL}

	var requestBodies, responseBodies []string
	read := func(dst *[]string, body io.ReadCloser) error {
		if body == nil {
			return nil
		}
		defer func() { _ = body.Close() }()
		b, err := io.ReadAll(body)
		*dst = append(*dst, string(b))
		return err
	}
	for _, id := range []string{"first", "second"} {
		client.Hooks.AddRequestEventSubscriber(RequestHookEventSubscriber{
			HookEventSubscriber: HookEventSubscriber{ID: id},
			Callback: func(_ context.Context, event RequestHookEvent) error {
				return read(&requestBodies, event.RequestBody)
			},
		})
		client.Hooks.AddResponseEventSubscriber(ResponseHookEventSubscriber{
			HookEventSubscriber: HookEventSubscriber{ID: id},
			Callback: func(_ context.Context, event ResponseHookEvent) error {
				return read(&responseBodies, event.ResponseBody)
			},
		})
	}

	address, err := client.CreateAddress(&Address{Street1: "417 Montgomery Street"}, nil)
	require.NoError(t, err)

	assert.Equal(t, "adr_123", address.ID)
	assert.Contains(t, sent, "417 Montgomery Street")
	assert.Equal(t, []string{sent, sent}, requestBodies)
	assert.Equal(t, []string{`{"id":"adr_123"}`, `{"id":"adr_123"}`}, responseBodies)
}
