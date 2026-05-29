package main

import (
	"context"
	"log"
	"net/http"

	"github.com/samueltorres/ci-explorer/internal/config"
	"github.com/samueltorres/ci-explorer/internal/data"
	"github.com/samueltorres/ci-explorer/internal/httpapi"
)

func main() {
	cfg := config.Load()
	store, err := data.Open(context.Background(), cfg.DataDir)
	if err != nil {
		log.Fatalf("open data store: %v", err)
	}
	defer store.Close()

	log.Printf("PRP CI Explorer listening on %s using %s", cfg.Addr, cfg.DataDir)
	if err := http.ListenAndServe(cfg.Addr, httpapi.New(store, cfg.DefaultBranch)); err != nil {
		log.Fatal(err)
	}
}
