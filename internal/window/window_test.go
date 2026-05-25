package window

import (
	"testing"
	"time"
)

func TestWindow_TopBasic(t *testing.T) {
	w := New(300)

	w.Add(Event{Query: "iphone", UserID: "u1", Timestamp: time.Now()})
	w.Add(Event{Query: "iphone", UserID: "u2", Timestamp: time.Now()})
	w.Add(Event{Query: "samsung", UserID: "u1", Timestamp: time.Now()})

	top := w.Top(10)
	if len(top) != 2 {
		t.Fatalf("expected 2 results, got %d", len(top))
	}
	if top[0].Query != "iphone" || top[0].Count != 2 {
		t.Errorf("top[0]: expected iphone/2, got %s/%d", top[0].Query, top[0].Count)
	}
	if top[1].Query != "samsung" || top[1].Count != 1 {
		t.Errorf("top[1]: expected samsung/1, got %s/%d", top[1].Query, top[1].Count)
	}
}

func TestWindow_TopNLimit(t *testing.T) {
	w := New(300)

	w.Add(Event{Query: "a", UserID: "u1", Timestamp: time.Now()})
	w.Add(Event{Query: "b", UserID: "u1", Timestamp: time.Now()})
	w.Add(Event{Query: "c", UserID: "u1", Timestamp: time.Now()})

	top := w.Top(2)
	if len(top) != 2 {
		t.Fatalf("expected 2, got %d", len(top))
	}
}

func TestWindow_Dedup(t *testing.T) {
	w := New(300)

	// Один пользователь повторяет запрос — только 1 засчитывается в бакете
	w.Add(Event{Query: "spam", UserID: "bot", Timestamp: time.Now()})
	w.Add(Event{Query: "spam", UserID: "bot", Timestamp: time.Now()})
	w.Add(Event{Query: "spam", UserID: "bot", Timestamp: time.Now()})

	top := w.Top(10)
	if len(top) != 1 || top[0].Count != 1 {
		t.Errorf("dedup failed: expected count=1, got %d", top[0].Count)
	}
}

func TestWindow_Stoplist(t *testing.T) {
	w := New(300)

	w.Add(Event{Query: "badword", UserID: "u1", Timestamp: time.Now()})
	w.Add(Event{Query: "good", UserID: "u1", Timestamp: time.Now()})

	w.SetStoplist(map[string]struct{}{"badword": {}})

	top := w.Top(10)
	if len(top) != 1 || top[0].Query != "good" {
		t.Fatalf("stoplist failed: expected only 'good', got %+v", top)
	}
}

func TestWindow_Expiry(t *testing.T) {
	// Маленькое окно: 2 бакета по 1с
	w := New(2)

	// Старое событие (3 секунды назад)
	old := time.Now().Add(-3 * time.Second)
	w.Add(Event{Query: "old", UserID: "u1", Timestamp: old})

	// Новое событие
	w.Add(Event{Query: "new", UserID: "u1", Timestamp: time.Now()})

	top := w.Top(10)

	// "old" должно быть вытеснено
	for _, qc := range top {
		if qc.Query == "old" {
			t.Errorf("old query should be expired")
		}
	}
}

func BenchmarkWindow_Add(b *testing.B) {
	w := New(300)
	e := Event{Query: "test", UserID: "u1", Timestamp: time.Now()}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.Timestamp = time.Now()
		w.Add(e)
	}
}

func BenchmarkWindow_Top(b *testing.B) {
	w := New(300)
	queries := []string{"iphone", "samsung", "xiaomi", "honor", "huawei", "nokia", "google", "oneplus", "nothing"}
	for i := 0; i < 10000; i++ {
		for _, q := range queries {
			w.Add(Event{Query: q, UserID: "u" + string(rune(i)), Timestamp: time.Now()})
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.Top(10)
	}
}
