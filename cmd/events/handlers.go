package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"tech-test/pkg/events"
)

type Error struct {
	Error string `json:"error"`
}

func CreateEventHandler(client events.Client) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var eventInput events.EventInput
		err := json.NewDecoder(r.Body).Decode(&eventInput)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Error{
				Error: fmt.Sprintf("Unable to parse request body: %s", err.Error()),
			})
			return
		}

		event, err := client.CreateEvent(&eventInput)
		if err != nil {
			switch err {
			case events.ErrNoTitle, events.ErrTitleTooLong, events.ErrEventTimesInconsistency:
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(Error{
					Error: fmt.Sprintf("Invalid event data: %s", err.Error()),
				})
				return

			default:
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(Error{
					Error: fmt.Sprintf("Error creating event: %s", err.Error()),
				})
				return
			}
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(event)
	})
}

func ListEventsHandler(client events.Client) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		events, err := client.ListEvents()
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(Error{
				Error: fmt.Sprintf("Error retrieving events information: %s", err.Error()),
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(events)
	})
}

func FindEventByIDHandler(client events.Client) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		strID := r.PathValue("id")
		if len(strID) == 0 {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Error{
				Error: "ID must be provided",
			})
			return
		}

		id, err := uuid.Parse(strID)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Error{
				Error: fmt.Sprintf("ID is not a valid UUID: %s", err.Error()),
			})
			return
		}

		event, err := client.FindEventByID(id)
		if err != nil {
			switch err {
			case events.ErrNotFound:
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(Error{
					Error: fmt.Sprintf("Could not find event with ID: %s", strID),
				})
				return

			default:
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(Error{
					Error: fmt.Sprintf("Error retrieving event information: %s", err.Error()),
				})
				return
			}
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(event)
	})
}
