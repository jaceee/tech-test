package main

import (
	"net/http"

	"tech-test/pkg/db"
	"tech-test/pkg/events"
)

func main() {
	db, err := db.Connect()
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()

	eventsClient := events.NewClient(db)

	mux.Handle("POST /events", CreateEventHandler(eventsClient))
	mux.Handle("GET /events", ListEventsHandler(eventsClient))
	mux.Handle("GET /events/{id}", FindEventByIDHandler(eventsClient))

	http.ListenAndServe(":8080", mux)
}
