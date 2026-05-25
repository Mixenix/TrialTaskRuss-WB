package window

import (
	"container/heap"
	"sync"
	"time"
)

type Event struct {
	Query     string
	UserID    string
	Timestamp time.Time
}

type bucket struct {
	counts map[string]int64
	dedup  map[string]struct{}
}

type Window struct {
	buckets  []bucket
	cursor   int64 // unix-секунда текущего бакета
	size     int   // количество бакетов
	agg      map[string]int64
	stoplist map[string]struct{}
	mu       sync.Mutex
}

func New(bucketCount int) *Window {
	b := make([]bucket, bucketCount)
	for i := range b {
		b[i] = bucket{
			counts: make(map[string]int64),
			dedup:  make(map[string]struct{}),
		}
	}
	return &Window{
		buckets:  b,
		cursor:   time.Now().Unix(),
		size:     bucketCount,
		agg:      make(map[string]int64),
		stoplist: make(map[string]struct{}),
	}
}

func (w *Window) SetStoplist(words map[string]struct{}) {
	w.mu.Lock()
	w.stoplist = words
	w.mu.Unlock()
}

func (w *Window) Add(e Event) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.purgeLocked(time.Now())

	// Событие старше окна — отбрасываем
	windowStart := time.Now().Add(-time.Duration(w.size) * time.Second)
	if e.Timestamp.Before(windowStart) {
		return
	}

	bucketIdx := int(e.Timestamp.Unix() % int64(w.size))
	b := &w.buckets[bucketIdx]

	dedupKey := e.UserID + "|" + e.Query
	if _, seen := b.dedup[dedupKey]; seen {
		return
	}
	b.dedup[dedupKey] = struct{}{}

	b.counts[e.Query]++
	w.agg[e.Query]++
}

func (w *Window) purgeLocked(now time.Time) {
	nowUnix := now.Unix()
	if nowUnix <= w.cursor {
		return
	}
	steps := int(nowUnix - w.cursor)
	if steps > w.size {
		steps = w.size // всё окно устарело, очищаем все бакеты
	}
	for i := 0; i < steps; i++ {
		w.cursor++
		idx := int(w.cursor % int64(w.size))
		b := &w.buckets[idx]
		for q, c := range b.counts {
			w.agg[q] -= c
			if w.agg[q] <= 0 {
				delete(w.agg, q)
			}
		}
		b.counts = make(map[string]int64)
		b.dedup = make(map[string]struct{})
	}
}

func (w *Window) Top(n int) []QueryCount {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.purgeLocked(time.Now())

	stop := w.stoplist

	pq := make(minHeap, 0, n)
	heap.Init(&pq)

	for q, c := range w.agg {
		if _, blocked := stop[q]; blocked {
			continue
		}
		if len(pq) < n {
			heap.Push(&pq, &QueryCount{q, c})
		} else if c > pq[0].Count {
			pq[0] = &QueryCount{q, c}
			heap.Fix(&pq, 0)
		}
	}

	result := make([]QueryCount, len(pq))
	for i := len(pq) - 1; i >= 0; i-- {
		result[i] = *pq[i]
	}
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return result
}

type QueryCount struct {
	Query string `json:"query"`
	Count int64  `json:"count"`
}

type minHeap []*QueryCount

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].Count < h[j].Count }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *minHeap) Push(x any) {
	*h = append(*h, x.(*QueryCount))
}

func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}
