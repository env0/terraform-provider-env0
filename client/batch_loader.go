package client

import (
	"slices"
	"sync"
)

// maxBatchIds is the most ids the environments and blueprints ids filters accept in one call.
const maxBatchIds = 100

// batchLoader groups concurrent reads by id into list calls filtered by ids. Terraform refreshes
// resources in parallel, and N single GETs otherwise cost N requests of the provider's rate limit.
// The first read is sent at once. Reads that arrive while a call is in flight queue up and go out
// together in the next one, so a batch grows with the load and a lone read waits for nothing.
type batchLoader[T any] struct {
	fetchMany func(ids []string) (map[string]T, error)
	fetchOne  func(id string) (T, error)

	mu      sync.Mutex
	queue   []string
	waiters map[string][]chan func(id string) (T, error)
	sending bool
	// disabled is set once a list call fails: the API, or this API key, can't serve the ids
	// filter, so the rest of the run reads with the single GET instead of paying for both.
	disabled bool
}

func newBatchLoader[T any](fetchMany func(ids []string) (map[string]T, error), fetchOne func(id string) (T, error)) *batchLoader[T] {
	return &batchLoader[T]{
		fetchMany: fetchMany,
		fetchOne:  fetchOne,
		waiters:   map[string][]chan func(id string) (T, error){},
	}
}

func (l *batchLoader[T]) get(id string) (T, error) {
	resolved := make(chan func(id string) (T, error), 1)

	l.mu.Lock()

	if l.disabled {
		l.mu.Unlock()

		return l.fetchOne(id)
	}

	if _, queued := l.waiters[id]; !queued {
		l.queue = append(l.queue, id)
	}

	l.waiters[id] = append(l.waiters[id], resolved)

	if !l.sending {
		l.sending = true

		go l.send()
	}

	l.mu.Unlock()

	return (<-resolved)(id)
}

// send makes one call at a time until the queue is empty.
func (l *batchLoader[T]) send() {
	for {
		l.mu.Lock()

		if len(l.queue) == 0 {
			l.sending = false
			l.mu.Unlock()

			return
		}

		ids := slices.Clone(l.queue[:min(len(l.queue), maxBatchIds)])
		l.queue = l.queue[len(ids):]

		var waiters []chan func(id string) (T, error)

		for _, id := range ids {
			waiters = append(waiters, l.waiters[id]...)
			delete(l.waiters, id)
		}

		disabled := l.disabled

		l.mu.Unlock()

		resolve := l.load(ids, disabled)

		for _, waiter := range waiters {
			waiter <- resolve
		}
	}
}

// load returns how each of ids is read. A lone id keeps the single GET: it costs one call either
// way, and the list endpoint may have a lower rate limit.
func (l *batchLoader[T]) load(ids []string, disabled bool) func(id string) (T, error) {
	if disabled {
		return l.fetchOne
	}

	if len(ids) == 1 {
		item, err := l.fetchOne(ids[0])

		return func(string) (T, error) { return item, err }
	}

	items, err := l.fetchMany(ids)
	// An API without the ids filter answers with the unfiltered list.
	if err != nil || !onlyRequested(items, ids) {
		l.mu.Lock()
		l.disabled = true
		l.mu.Unlock()

		return l.fetchOne
	}

	// An id missing from the list may be one the API key can't list rather than a deleted one, so
	// only the single GET decides that it is gone.
	return func(id string) (T, error) {
		if item, ok := items[id]; ok {
			return item, nil
		}

		return l.fetchOne(id)
	}
}

func onlyRequested[T any](items map[string]T, ids []string) bool {
	for id := range items {
		if !slices.Contains(ids, id) {
			return false
		}
	}

	return true
}
