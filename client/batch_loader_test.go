package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/env0/terraform-provider-env0/client/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type fakeFetches struct {
	mu      sync.Mutex
	calls   int
	batches [][]string
	singles []string
	missing map[string]bool
	failAll bool
	// unfiltered answers a list call with an id that wasn't asked for, like an API without the filter.
	unfiltered bool
	// gate, when set, holds the next call until it is closed.
	gate chan struct{}
	held bool
}

func rateLimited() bool { return true }

func (f *fakeFetches) record(batch []string, single string) {
	f.mu.Lock()
	f.calls++
	hold := f.gate != nil && !f.held
	f.held = f.held || hold

	if batch != nil {
		f.batches = append(f.batches, batch)
	} else {
		f.singles = append(f.singles, single)
	}
	f.mu.Unlock()

	if hold {
		<-f.gate
	}
}

// holdNext makes the next call wait until the returned func releases it.
func (f *fakeFetches) holdNext() func() {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.gate = make(chan struct{})
	f.held = false

	return func() { close(f.gate) }
}

func (f *fakeFetches) holding() bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.held
}

func (f *fakeFetches) fetchMany(ids []string) (map[string]string, error) {
	f.record(ids, "")

	if f.failAll {
		return nil, errors.New("list failed")
	}

	items := map[string]string{}

	for _, id := range ids {
		if !f.missing[id] {
			items[id] = "batched " + id
		}
	}

	if f.unfiltered {
		items["not-requested"] = "batched not-requested"
	}

	return items, nil
}

func (f *fakeFetches) fetchOne(id string) (string, error) {
	f.record(nil, id)

	if f.missing[id] {
		return "", errors.New("not found")
	}

	return "single " + id, nil
}

func (l *batchLoader[T]) waiting() int {
	l.mu.Lock()
	defer l.mu.Unlock()

	count := 0
	for _, waiters := range l.waiters {
		count += len(waiters)
	}

	return count
}

// getConcurrently holds the loader's first call (a lone read of "first") on a gate, starts one
// read per id, waits until all of them wait behind it, then releases the gate.
func getConcurrently(t *testing.T, f *fakeFetches, loader *batchLoader[string], ids []string) map[string]string {
	t.Helper()

	release := f.holdNext()

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		results = map[string]string{}
	)

	get := func(id string) {
		item, err := loader.get(id)
		if err != nil {
			item = "error: " + err.Error()
		}

		mu.Lock()
		defer mu.Unlock()

		results[id] = item
	}

	wg.Go(func() { get("first") })
	require.Eventually(t, f.holding, 5*time.Second, time.Millisecond)

	for _, id := range ids {
		wg.Go(func() { get(id) })
	}

	require.Eventually(t, func() bool { return loader.waiting() == len(ids) }, 5*time.Second, time.Millisecond)
	release()
	wg.Wait()

	return results
}

func TestBatchLoader(t *testing.T) {
	t.Run("a lone read sends the single GET", func(t *testing.T) {
		f := &fakeFetches{}
		loader := newBatchLoader(f.fetchMany, f.fetchOne, rateLimited)

		item, err := loader.get("a")

		require.NoError(t, err)
		assert.Equal(t, "single a", item)
		assert.Empty(t, f.batches)
		assert.Equal(t, []string{"a"}, f.singles)
	})

	t.Run("reads send the single GET at once while the rate limiter has room", func(t *testing.T) {
		f := &fakeFetches{}

		var limited atomic.Bool

		limited.Store(true)
		loader := newBatchLoader(f.fetchMany, f.fetchOne, limited.Load)
		release := f.holdNext()

		var wg sync.WaitGroup

		wg.Go(func() { _, _ = loader.get("held") })
		require.Eventually(t, f.holding, 5*time.Second, time.Millisecond)
		limited.Store(false)

		var done atomic.Int32

		for _, id := range []string{"a", "b", "c"} {
			wg.Go(func() {
				_, _ = loader.get(id)

				done.Add(1)
			})
		}

		// None of them waits for the held call.
		require.Eventually(t, func() bool { return done.Load() == 3 }, 5*time.Second, time.Millisecond)
		release()
		wg.Wait()

		assert.Empty(t, f.batches)
		assert.ElementsMatch(t, []string{"held", "a", "b", "c"}, f.singles)
	})

	t.Run("N concurrent reads send ceil(N/25) list calls", func(t *testing.T) {
		f := &fakeFetches{}
		loader := newBatchLoader(f.fetchMany, f.fetchOne, rateLimited)

		ids := make([]string, 60)
		for i := range ids {
			ids[i] = fmt.Sprintf("id-%d", i)
		}

		results := getConcurrently(t, f, loader, ids)

		require.Len(t, f.batches, 3)
		assert.Len(t, f.batches[0], 25)
		assert.Len(t, f.batches[1], 25)
		assert.Len(t, f.batches[2], 10)
		assert.Equal(t, []string{"first"}, f.singles)

		for _, id := range ids {
			assert.Equal(t, "batched "+id, results[id])
		}
	})

	t.Run("an id missing from the list falls back to the single GET", func(t *testing.T) {
		f := &fakeFetches{missing: map[string]bool{"deleted": true}}
		loader := newBatchLoader(f.fetchMany, f.fetchOne, rateLimited)

		results := getConcurrently(t, f, loader, []string{"visible", "deleted"})

		require.Len(t, f.batches, 1)
		assert.ElementsMatch(t, []string{"visible", "deleted"}, f.batches[0])
		assert.ElementsMatch(t, []string{"first", "deleted"}, f.singles)
		assert.Equal(t, "batched visible", results["visible"])
		// Only the single GET decides that an id is gone.
		assert.Equal(t, "error: not found", results["deleted"])
	})

	for name, f := range map[string]*fakeFetches{
		"a failed list call":   {failAll: true},
		"an unfiltered answer": {unfiltered: true},
	} {
		t.Run(name+" falls back to the single GET and stops batching", func(t *testing.T) {
			loader := newBatchLoader(f.fetchMany, f.fetchOne, rateLimited)

			results := getConcurrently(t, f, loader, []string{"a", "b"})

			assert.ElementsMatch(t, []string{"first", "a", "b"}, f.singles)
			assert.Equal(t, "single a", results["a"])
			assert.Equal(t, "single b", results["b"])

			// With batching still on, these would queue behind the held read and go out as a list call.
			release := f.holdNext()

			var (
				wg   sync.WaitGroup
				done atomic.Int32
			)

			wg.Go(func() { _, _ = loader.get("held") })
			require.Eventually(t, f.holding, 5*time.Second, time.Millisecond)

			for _, id := range []string{"c", "d", "e"} {
				wg.Go(func() {
					_, _ = loader.get(id)

					done.Add(1)
				})
			}

			require.Eventually(t, func() bool { return int(done.Load())+loader.waiting() == 3 }, 5*time.Second, time.Millisecond)
			release()
			wg.Wait()

			assert.Len(t, f.batches, 1)
			assert.ElementsMatch(t, []string{"first", "a", "b", "held", "c", "d", "e"}, f.singles)
		})
	}

	t.Run("concurrent reads of one id send it once", func(t *testing.T) {
		f := &fakeFetches{}
		loader := newBatchLoader(f.fetchMany, f.fetchOne, rateLimited)
		release := f.holdNext()

		var (
			wg    sync.WaitGroup
			items [5]string
			errs  [5]error
		)

		wg.Go(func() { _, _ = loader.get("first") })
		require.Eventually(t, f.holding, 5*time.Second, time.Millisecond)

		for i := range 5 {
			wg.Go(func() { items[i], errs[i] = loader.get("same") })
		}

		require.Eventually(t, func() bool { return loader.waiting() == 5 }, 5*time.Second, time.Millisecond)
		release()
		wg.Wait()

		for i := range 5 {
			require.NoError(t, errs[i])
			assert.Equal(t, "single same", items[i])
		}

		assert.Empty(t, f.batches)
		assert.Equal(t, []string{"first", "same"}, f.singles)
	})
}

// rateLimitedHttpClient is an http client whose rate limit has held requests back.
type rateLimitedHttpClient struct {
	*http.MockHttpClientInterface
}

func (rateLimitedHttpClient) RateLimited() bool { return true }

func TestApiClientBatchesReadsOnceRateLimited(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockHttp := http.NewMockHttpClientInterface(ctrl)
	apiClient := NewApiClient(rateLimitedHttpClient{mockHttp}, "", "").(*ApiClient)
	apiClient.cachedOrganizationId = "org-id"

	held := make(chan struct{})
	release := make(chan struct{})

	mockHttp.EXPECT().
		Get("/environments/first", gomock.Any(), gomock.Any()).
		Do(func(path string, params map[string]string, response *Environment) {
			close(held)
			<-release

			*response = Environment{Id: "first"}
		})

	var listedIds []string

	mockHttp.EXPECT().
		Get("/environments", gomock.Any(), gomock.Any()).
		Do(func(path string, params map[string]string, response *[]Environment) {
			listedIds = strings.Split(params["ids"], ",")
			*response = []Environment{{Id: "a"}, {Id: "b"}}
		})

	var (
		wg      sync.WaitGroup
		results [2]Environment
		errs    [2]error
	)

	wg.Go(func() { _, _ = apiClient.Environment("first") })
	<-held

	for i, id := range []string{"a", "b"} {
		wg.Go(func() { results[i], errs[i] = apiClient.Environment(id) })
	}

	require.Eventually(t, func() bool { return apiClient.environmentLoader.waiting() == 2 }, 5*time.Second, time.Millisecond)
	close(release)
	wg.Wait()

	require.NoError(t, errs[0])
	require.NoError(t, errs[1])
	assert.Equal(t, "a", results[0].Id)
	assert.Equal(t, "b", results[1].Id)
	assert.ElementsMatch(t, []string{"a", "b"}, listedIds)
}

func TestListCallsByIds(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockHttp := http.NewMockHttpClientInterface(ctrl)
	apiClient := NewApiClient(mockHttp, "", "").(*ApiClient)
	apiClient.cachedOrganizationId = "org-id"

	t.Run("environments", func(t *testing.T) {
		mockHttp.EXPECT().
			Get("/environments", map[string]string{
				"organizationId": "org-id",
				"ids":            "a,b",
				"excludeFields":  environmentExcludeFields,
				"limit":          "25",
			}, gomock.Any()).
			Do(func(path string, params any, response *[]Environment) {
				*response = []Environment{{Id: "a", Name: "env a"}}
			})

		environments, err := apiClient.environmentsByIds([]string{"a", "b"})

		require.NoError(t, err)
		assert.Equal(t, map[string]Environment{"a": {Id: "a", Name: "env a"}}, environments)
	})

	t.Run("templates", func(t *testing.T) {
		mockHttp.EXPECT().
			Get("/blueprints", map[string]string{
				"organizationId": "org-id",
				"ids":            "a,b",
			}, gomock.Any()).
			Do(func(path string, params any, response *[]Template) {
				*response = []Template{{Id: "b", Name: "template b"}}
			})

		templates, err := apiClient.templatesByIds([]string{"a", "b"})

		require.NoError(t, err)
		assert.Equal(t, map[string]Template{"b": {Id: "b", Name: "template b"}}, templates)
	})

	t.Run("state access configurations", func(t *testing.T) {
		mockHttp.EXPECT().
			Get("/remote-backend/states/access-control", map[string]string{
				"organizationId": "org-id",
				"environmentIds": "a,b",
			}, gomock.Any()).
			Do(func(path string, params any, response *[]RemoteStateAccessConfiguration) {
				*response = []RemoteStateAccessConfiguration{
					{EnvironmentId: "a", AllowedProjectIds: []string{"p"}},
					{EnvironmentId: "b", AccessibleFromEntireOrganization: true},
				}
			})

		configurations, err := apiClient.remoteStateAccessConfigurationsByIds([]string{"a", "b"})

		require.NoError(t, err)
		assert.Equal(t, map[string]*RemoteStateAccessConfiguration{
			"a": {EnvironmentId: "a", AllowedProjectIds: []string{"p"}},
			"b": {EnvironmentId: "b", AccessibleFromEntireOrganization: true},
		}, configurations)
	})

	t.Run("drift detections", func(t *testing.T) {
		mockHttp.EXPECT().
			Get("/scheduling/drift-detection/environments", map[string]string{
				"organizationId": "org-id",
				"environmentIds": "a,b",
			}, gomock.Any()).
			DoAndReturn(func(path string, params any, response any) error {
				return json.Unmarshal([]byte(`[{"environmentId":"b","cron":"0 * * * *","enabled":true,"autoDriftRemediation":"DISABLED","organizationId":"org-id"}]`), response)
			})

		driftDetections, err := apiClient.environmentDriftDetectionsByIds([]string{"a", "b"})

		require.NoError(t, err)
		assert.Equal(t, map[string]EnvironmentSchedulingExpression{
			"b": {Cron: "0 * * * *", Enabled: true, AutoDriftRemediation: "DISABLED"},
		}, driftDetections)
	})
}

// TestApiClientBatchesEnvironmentSettingReadsOnceRateLimited checks that the state access and drift
// detection reads go through their batch loaders: reads queued behind a call in flight go out in one
// list call.
func TestApiClientBatchesEnvironmentSettingReadsOnceRateLimited(t *testing.T) {
	type batchedRead struct {
		name       string
		singlePath string
		listPath   string
		listBody   string
		read       func(apiClient *ApiClient, id string) (string, error)
		waiting    func(apiClient *ApiClient) int
	}

	reads := []batchedRead{
		{
			name:       "state access",
			singlePath: "/remote-backend/states/first/access-control",
			listPath:   "/remote-backend/states/access-control",
			listBody:   `[{"environmentId":"a","accessibleFromEntireOrganization":true},{"environmentId":"b","accessibleFromEntireOrganization":true}]`,
			read: func(apiClient *ApiClient, id string) (string, error) {
				configuration, err := apiClient.RemoteStateAccessConfiguration(id)
				if err != nil {
					return "", err
				}

				return configuration.EnvironmentId, nil
			},
			waiting: func(apiClient *ApiClient) int { return apiClient.stateAccessLoader.waiting() },
		},
		{
			name:       "drift detection",
			singlePath: "/scheduling/drift-detection/environments/first",
			listPath:   "/scheduling/drift-detection/environments",
			listBody:   `[{"environmentId":"a","cron":"a","enabled":true},{"environmentId":"b","cron":"b","enabled":true}]`,
			read: func(apiClient *ApiClient, id string) (string, error) {
				driftDetection, err := apiClient.EnvironmentDriftDetection(id)

				return driftDetection.Cron, err
			},
			waiting: func(apiClient *ApiClient) int { return apiClient.driftDetectionLoader.waiting() },
		},
	}

	for _, read := range reads {
		t.Run(read.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockHttp := http.NewMockHttpClientInterface(ctrl)
			apiClient := NewApiClient(rateLimitedHttpClient{mockHttp}, "", "").(*ApiClient)
			apiClient.cachedOrganizationId = "org-id"

			held := make(chan struct{})
			release := make(chan struct{})

			mockHttp.EXPECT().
				Get(read.singlePath, gomock.Any(), gomock.Any()).
				DoAndReturn(func(path string, params any, response any) error {
					close(held)
					<-release

					return nil
				})

			var listedIds []string

			mockHttp.EXPECT().
				Get(read.listPath, gomock.Any(), gomock.Any()).
				DoAndReturn(func(path string, params map[string]string, response any) error {
					listedIds = strings.Split(params["environmentIds"], ",")

					return json.Unmarshal([]byte(read.listBody), response)
				})

			var (
				wg      sync.WaitGroup
				results [2]string
				errs    [2]error
			)

			wg.Go(func() { _, _ = read.read(apiClient, "first") })
			<-held

			for i, id := range []string{"a", "b"} {
				wg.Go(func() { results[i], errs[i] = read.read(apiClient, id) })
			}

			require.Eventually(t, func() bool { return read.waiting(apiClient) == 2 }, 5*time.Second, time.Millisecond)
			close(release)
			wg.Wait()

			require.NoError(t, errs[0])
			require.NoError(t, errs[1])
			assert.Equal(t, [2]string{"a", "b"}, results)
			assert.ElementsMatch(t, []string{"a", "b"}, listedIds)
		})
	}
}
