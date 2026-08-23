package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"example.com/habitat-response-coordinator/internal/clock"
	"example.com/habitat-response-coordinator/internal/config"
	"example.com/habitat-response-coordinator/internal/httpapi"
	"example.com/habitat-response-coordinator/internal/service"
	"example.com/habitat-response-coordinator/internal/store"
)

func main() {
	addrDefault := os.Getenv("FIELD_PULSE_ADDR")
	if addrDefault == "" {
		addrDefault = ":8080"
	}
	addr := flag.String("addr", addrDefault, "HTTP listen address")
	flag.Parse()
	settings := config.New(*addr)
	repository := store.NewMemoryRepository()
	serviceLayer := service.NewCoordinator(repository, clock.Real{})
	handler := httpapi.NewServer(settings, serviceLayer)
	log.Printf("habitat response coordinator listening on %s", settings.Address)
	if err := http.ListenAndServe(settings.Address, handler); err != nil {
		log.Fatal(err)
	}
}
