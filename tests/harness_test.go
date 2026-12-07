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
		apiKeyCreatedAgo("6", "api-key-ip-allowlist-abcde", old, now),
		apiKeyCreatedAgo("7", "api-key-wknoanlc", old, now),
		apiKeyCreatedAgo("young", "api-key-qwertyui", 10*time.Minute, now),
		apiKeyCreatedAgo("ci-key", "TF provider repo Integration tests ", 365*24*time.Hour, now),
		apiKeyCreatedAgo("hand-made", "taskcreds-atl-305", 365*24*time.Hour, now),
		apiKeyCreatedAgo("upper-case-suffix", "api-key-ABCDE", old, now),
		apiKeyCreatedAgo("other-suffix-length", "api-key-abcdef", old, now),
		{Id: "no-created-at", Name: "api-key-abcde"},
	}

	var ids []string
	for _, apiKey := range leakedTestApiKeys(apiKeys, now) {
		ids = append(ids, apiKey.Id)
	}

	assert.Equal(t, []string{"1", "2", "3", "4", "5", "6", "7"}, ids)
}

func TestDeleteLeakedTestApiKeys(t *testing.T) {
	now := time.Now()
	leakedApiKey := apiKeyCreatedAgo("auth0|leaked", "api-key-abcde", 30*24*time.Hour, now)
	youngApiKey := apiKeyCreatedAgo("auth0|young", "api-key-fghij", 0, now)
	ciApiKey := apiKeyCreatedAgo("auth0|ci", "TF provider repo Integration tests ", 365*24*time.Hour, now)

	t.Run("deletes only the leaked keys", func(t *testing.T) {
		mock := client.NewMockApiClientInterface(gomock.NewController(t))
		mock.EXPECT().ApiKeys().Return([]client.ApiKey{leakedApiKey, youngApiKey, ciApiKey}, nil)
		mock.EXPECT().ApiKeyDelete("auth0|leaked").Return(nil)

		require.NoError(t, deleteLeakedTestApiKeys(mock))
	})

	t.Run("returns the delete error", func(t *testing.T) {
		mock := client.NewMockApiClientInterface(gomock.NewController(t))
		mock.EXPECT().ApiKeys().Return([]client.ApiKey{leakedApiKey}, nil)
		mock.EXPECT().ApiKeyDelete("auth0|leaked").Return(errors.New("boom"))

		require.ErrorContains(t, deleteLeakedTestApiKeys(mock), "boom")
	})
}
