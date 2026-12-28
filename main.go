// Shortlink-api is a small URL shortener built to practise running Go on Kubernetes.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	s := &Server{store: NewStore()}
	srv := &http.Server{Addr: ":8080", Handler: s.Routes(), ReadHeaderTimeout: 5 * time.Second}

	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	s.ready.Store(true)
	log.Println("listening on :8080")

	<-ctx.Done()
	log.Println("shutting down")
	s.ready.Store(false)

	timeout, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := srv.Shutdown(timeout); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
	log.Println("all requests finished")
}
