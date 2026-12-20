package easypost

import (
	"reflect"
	"strings"
)

func (c *ClientTests) TestWebhookCreate() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	webhook, err := client.CreateWebhook(
		&CreateUpdateWebhookOptions{
			URL:           c.fixture.WebhookURL(),
			WebhookSecret: c.fixture.WebhookSecret(),
			CustomHeaders: c.fixture.WebhookCustomHeaders(),
		},
	)
	require.NoError(err)

	assert.Equal(reflect.TypeOf(&Webhook{}), reflect.TypeOf(webhook))
	assert.True(strings.HasPrefix(webhook.ID, "hook_"))
	assert.Equal(c.fixture.WebhookURL(), webhook.URL)
	assert.Equal(c.fixture.WebhookCustomHeaders(), webhook.CustomHeaders)

	err = client.DeleteWebhook(webhook.ID) // we are deleting the webhook here, so we don't keep sending events to a dead webhook.
	require.NoError(err)

	require.NoError(err)
}

func (c *ClientTests) TestWebhookRetrieve() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	webhook, err := client.CreateWebhook(
		&CreateUpdateWebhookOptions{
			URL: c.fixture.WebhookURL(),
		},
	)
	require.NoError(err)

	retrievedWebhook, err := client.GetWebhook(webhook.ID)
	require.NoError(err)

	assert.Equal(reflect.TypeOf(&Webhook{}), reflect.TypeOf(retrievedWebhook))
	assert.Equal(webhook, retrievedWebhook)

	err = client.DeleteWebhook(retrievedWebhook.ID) // we are deleting the webhook here, so we don't keep sending events to a dead webhook.
	require.NoError(err)

	require.NoError(err)
}

func (c *ClientTests) TestWebhookAll() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	webhooks, err := client.ListWebhooks()
	require.NoError(err)

	assert.LessOrEqual(len(webhooks), c.fixture.pageSize())
	for _, webhook := range webhooks {
		assert.Equal(reflect.TypeOf(&Webhook{}), reflect.TypeOf(webhook))
	}
}

func (c *ClientTests) TestWebhookDelete() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	webhook, err := client.CreateWebhook(
		&CreateUpdateWebhookOptions{
			URL: c.fixture.WebhookURL(),
		},
	)
	require.NoError(err)

	assert.Equal(reflect.TypeOf(&Webhook{}), reflect.TypeOf(webhook))
	assert.True(strings.HasPrefix(webhook.ID, "hook_"))
	assert.Equal(c.fixture.WebhookURL(), webhook.URL)

	err = client.DeleteWebhook(webhook.ID)
	require.NoError(err)

	// This endpoint/method does not return anything, just make sure the request doesn't fail
	require.NoError(err)
}

func (c *ClientTests) TestWebhookUpdate() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	webhook, err := client.CreateWebhook(
		&CreateUpdateWebhookOptions{
			URL: c.fixture.WebhookURL(),
		},
	)
	require.NoError(err)

	updatedWebhook, err := client.UpdateWebhook(
		webhook.ID,
		&CreateUpdateWebhookOptions{
			WebhookSecret: c.fixture.WebhookSecret(),
			CustomHeaders: c.fixture.WebhookCustomHeaders(),
		},
	)

	require.NoError(err)

	assert.Equal(reflect.TypeOf(&Webhook{}), reflect.TypeOf(updatedWebhook))
	assert.Equal(c.fixture.WebhookCustomHeaders(), updatedWebhook.CustomHeaders)

	err = client.DeleteWebhook(updatedWebhook.ID)
	require.NoError(err)
}

func (c *ClientTests) TestWebhookCreateWithSecret() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	webhook, err := client.CreateWebhook(
		&CreateUpdateWebhookOptions{
			URL:           c.fixture.WebhookURL(),
			WebhookSecret: c.fixture.WebhookSecret(),
		},
	)
	require.NoError(err)

	assert.Equal(reflect.TypeOf(&Webhook{}), reflect.TypeOf(webhook))
	assert.True(strings.HasPrefix(webhook.ID, "hook_"))
	assert.Equal(c.fixture.WebhookURL(), webhook.URL)

	err = client.DeleteWebhook(webhook.ID) // we are deleting the webhook here, so we don't keep sending events to a dead webhook.
	require.NoError(err)
}

func (c *ClientTests) TestWebhookUpdateWithSecret() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	webhook, err := client.CreateWebhook(
		&CreateUpdateWebhookOptions{
			URL: c.fixture.WebhookURL(),
		},
	)
	require.NoError(err)

	updatedWebhook, err := client.UpdateWebhook(webhook.ID,
		&CreateUpdateWebhookOptions{
			WebhookSecret: c.fixture.WebhookSecret(),
		},
	)
	require.NoError(err)

	assert.Equal(reflect.TypeOf(&Webhook{}), reflect.TypeOf(updatedWebhook))

	err = client.DeleteWebhook(updatedWebhook.ID)
	require.NoError(err)
}

func (c *ClientTests) TestValidateWebhook() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	headers := map[string]interface{}{
		"X-Hmac-Signature": c.fixture.WebhookHmacSignature(),
	}

	webhookBody, err := client.ValidateWebhook(c.fixture.EventBody(), headers, c.fixture.WebhookSecret())
	require.NoError(err)

	assert.Equal(webhookBody.Description, "tracker.updated")
	assert.Equal(webhookBody.Result.(*Tracker).Weight, 614.4) // Ensure we convert floats properly
}

func (c *ClientTests) TestValidateWebhookCaseInsensitiveHeader() {
	client := c.testClient()
	assert, require := c.Assert(), c.Require()

	for _, headerName := range []string{"x-hmac-signature", "X-HMAC-SIGNATURE", "x-Hmac-Signature"} {
		headers := map[string]interface{}{
			headerName: c.fixture.WebhookHmacSignature(),
		}

		webhookBody, err := client.ValidateWebhook(c.fixture.EventBody(), headers, c.fixture.WebhookSecret())
		require.NoError(err)

		assert.Equal(webhookBody.Description, "tracker.updated")
	}
}

func (c *ClientTests) TestValidateWebhookInvalidSecret() {
	client := c.testClient()
	assert := c.Assert()

	webhookSecret := "invalid_secret"
	headers := map[string]interface{}{
		"X-Hmac-Signature": "some-signature",
	}

	_, err := client.ValidateWebhook(c.fixture.EventBody(), headers, webhookSecret)
	assert.Error(err)
}

func (c *ClientTests) TestValidateWebhookMissingSecret() {
	client := c.testClient()
	assert := c.Assert()

	webhookSecret := c.fixture.WebhookSecret()
	headers := map[string]interface{}{
		"some-header": "some-value",
	}

	_, err := client.ValidateWebhook(c.fixture.EventBody(), headers, webhookSecret)
	assert.Error(err)
}
