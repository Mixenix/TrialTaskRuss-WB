package broker

import (
	"encoding/json"
	"log"
	"time"

	"github.com/amirsafin/search-trends/internal/window"
	"github.com/nats-io/nats.go"
)

type Event struct {
	Query     string    `json:"query"`
	UserID    string    `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
}

func Subscribe(nc *nats.Conn, subject string, w *window.Window) error {
	_, err := nc.Subscribe(subject, func(msg *nats.Msg) {
		var e Event
		if err := json.Unmarshal(msg.Data, &e); err != nil {
			log.Printf("broker: bad payload: %v", err)
			return
		}
		if e.Query == "" {
			return
		}

		w.Add(window.Event{
			Query:     e.Query,
			UserID:    e.UserID,
			Timestamp: e.Timestamp,
		})
	})
	return err
}
