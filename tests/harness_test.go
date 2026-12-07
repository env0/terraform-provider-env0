package main

import (
	"errors"
	"testing"
	"time"

	"github.com/env0/terraform-provider-env0/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type notFoundError struct{}

func (notFoundError) Error() string { return "404 Not Found" }

func (notFoundError) NotFound() bool { return true }

func apiKeyCreatedAgo(id string, name string, age time.Duration, now time.Time) client.ApiKey {
	return client.ApiKey{Id: id, Name: name, CreatedAt: now.Add(-age).Format(time.RFC3339Nano)}
}

func TestLeakedTestApiKeys(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	old := 4 * time.Hour

	apiKeys := []client.ApiKey{
		apiKeyCreatedAgo("1", "my-little-user-api-key-kddborgp", 7*24*time.Hour, now),
		apiKeyCreatedAgo("2", "my-little-api-key-abcde", old, now),
		apiKeyCreatedAgo("3", "omitted-api-key-secret-abcde", old, now),
		apiKeyCreatedAgo("4", "api-key-with-permissions-abcde", old, now),
		apiKeyCreatedAgo("5", "api-key-custom-role-abcde", old, now),
		apiKeyCreatedAgo("8", "custom-role-api-key-wknoanlc", old, now),
		apiKeyCreatedAgo("6", "api-key-ip-allowlist-abcde", old, now),
		apiKeyCreatedAgo("plain-api-key-prefix", "api-key-readonly", old, now),
		apiKeyCreatedAgo("young", "my-little-api-key-qwertyui", 10*time.Minute, now),
		apiKeyCreatedAgo("ci-key", "TF provider repo Integration tests ", 365*24*time.Hour, now),
		apiKeyCreatedAgo("hand-made", "deploy-key", 365*24*time.Hour, now),
		apiKeyCreatedAgo("upper-case-suffix", "my-little-api-key-ABCDE", old, now),
		apiKeyCreatedAgo("other-suffix-length", "my-little-api-key-abcdef", old, now),
		{Id: "no-created-at", Name: "my-little-api-key-abcde"},
	}

	var ids []string
	for _, apiKey := range leakedTestApiKeys(apiKeys, now) {
		ids = append(ids, apiKey.Id)
	}

	assert.Equal(t, []string{"1", "2", "3", "4", "5", "8", "6"}, ids)
}

func TestDeleteLeakedTestApiKeys(t *testing.T) {
	now := time.Now()
	leakedApiKey := apiKeyCreatedAgo("auth0|leaked", "my-little-api-key-abcde", 30*24*time.Hour, now)
	youngApiKey := apiKeyCreatedAgo("auth0|young", "my-little-api-key-fghij", 0, now)
	ciApiKey := apiKeyCreatedAgo("auth0|ci", "TF provider repo Integration tests ", 365*24*time.Hour, now)

	t.Run("deletes only the leaked keys", func(t *testing.T) {
		mock := client.NewMockApiClientInterface(gomock.NewController(t))
		mock.EXPECT().ApiKeys().Return([]client.ApiKey{leakedApiKey, youngApiKey, ciApiKey}, nil)
		mock.EXPECT().ApiKeyDelete("auth0|leaked").Return(nil)

		require.NoError(t, deleteLeakedTestApiKeys(mock))
	})

	t.Run("skips a key another run deleted", func(t *testing.T) {
		otherLeakedApiKey := apiKeyCreatedAgo("auth0|other", "my-little-api-key-klmno", 30*24*time.Hour, now)
		mock := client.NewMockApiClientInterface(gomock.NewController(t))
		mock.EXPECT().ApiKeys().Return([]client.ApiKey{leakedApiKey, otherLeakedApiKey}, nil)
		mock.EXPECT().ApiKeyDelete("auth0|leaked").Return(notFoundError{})
		mock.EXPECT().ApiKeyDelete("auth0|other").Return(nil)

		require.NoError(t, deleteLeakedTestApiKeys(mock))
	})

	t.Run("keeps deleting after a failed delete and returns the error", func(t *testing.T) {
		otherLeakedApiKey := apiKeyCreatedAgo("auth0|other", "my-little-api-key-klmno", 30*24*time.Hour, now)
		mock := client.NewMockApiClientInterface(gomock.NewController(t))
		mock.EXPECT().ApiKeys().Return([]client.ApiKey{leakedApiKey, otherLeakedApiKey}, nil)
		mock.EXPECT().ApiKeyDelete("auth0|leaked").Return(errors.New("boom"))
		mock.EXPECT().ApiKeyDelete("auth0|other").Return(nil)

		require.ErrorContains(t, deleteLeakedTestApiKeys(mock), "boom")
	})
}
