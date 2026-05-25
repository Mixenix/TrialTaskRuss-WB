package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/amirsafin/search-trends/internal/api"
	"github.com/amirsafin/search-trends/internal/broker"
	"github.com/amirsafin/search-trends/internal/config"
	"github.com/amirsafin/search-trends/internal/stoplist"
	"github.com/amirsafin/search-trends/internal/window"
	"github.com/nats-io/nats.go"
)

func main() {
	cfg := config.Load()

	nc, err := nats.Connect(cfg.NATSURL)
	if err != nil {
		log.Fatalf("nats connect: %v", err)
	}
	defer nc.Close()
	log.Printf("nats connected to %s", cfg.NATSURL)

	w := window.New(cfg.BucketCount)
	sl := stoplist.New()

	if err := broker.Subscribe(nc, cfg.NATSSubject, w); err != nil {
		log.Fatalf("nats subscribe: %v", err)
	}
	log.Printf("subscribed to %s", cfg.NATSSubject)

	handler := api.New(w, sl)
	mux := http.NewServeMux()
	handler.Register(mux)

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: mux}

	go func() {
		log.Printf("http server on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http: %v", err)
		}
	}()

	// Graceful shutdown
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	log.Println("shutting down...")
	srv.Close()
}
