package client

import (
	"slices"
	"sync"
	"sync/atomic"
)

// maxBatchIds caps the ids in one list call. The ids filters accept up to 100, but every environment
// carries its deployment output, and 25 keeps a response well under the API's 6 MB cap.
const maxBatchIds = 25

// read returns the item with this id.
type read[T any] func(id string) (T, error)

// batchLoader groups concurrent reads by id into list calls filtered by ids, once the rate limit has
// held requests back. From then on the run (a refresh of a large state) is bound by the limit, and
// N single GETs cost N of its slots. Before that a read sends its single GET at once: a batched
// read waits for the call in flight, which costs more than the request it saves.
//
// Batched reads that arrive while a call is in flight queue up and go out together in the next
// one, so a batch grows with the load.
type batchLoader[T any] struct {
	fetchMany   func(ids []string) (map[string]T, error)
	fetchOne    read[T]
	rateLimited func() bool
	// disabled is set once a list call fails or comes back unfiltered: the API, or this API key,
	// can't serve the ids filter, so the rest of the run doesn't pay for both calls.
	disabled atomic.Bool

	mu      sync.Mutex
	queue   []string
	waiters map[string][]chan read[T]
	sending bool
}

func newBatchLoader[T any](fetchMany func(ids []string) (map[string]T, error), fetchOne read[T], rateLimited func() bool) *batchLoader[T] {
	return &batchLoader[T]{
		fetchMany:   fetchMany,
		fetchOne:    fetchOne,
		rateLimited: rateLimited,
		waiters:     map[string][]chan read[T]{},
	}
}

func (l *batchLoader[T]) get(id string) (T, error) {
	if l.disabled.Load() || !l.rateLimited() {
		return l.fetchOne(id)
	}

	resolved := make(chan read[T], 1)

	l.mu.Lock()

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

		var waiters []chan read[T]

		for _, id := range ids {
			waiters = append(waiters, l.waiters[id]...)
			delete(l.waiters, id)
		}

		l.mu.Unlock()

		resolve := l.load(ids)

		for _, waiter := range waiters {
			waiter <- resolve
		}
	}
}

// load returns how each of ids is read. A lone id keeps the single GET: it costs one call either
// way, and the list endpoint may have a lower rate limit.
func (l *batchLoader[T]) load(ids []string) read[T] {
	if l.disabled.Load() {
		return l.fetchOne
	}

	if len(ids) == 1 {
		item, err := l.fetchOne(ids[0])

		return func(string) (T, error) { return item, err }
	}

	items, err := l.fetchMany(ids)
	// An API without the ids filter answers with the unfiltered list.
	if err != nil || !onlyRequested(items, ids) {
		l.disabled.Store(true)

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
