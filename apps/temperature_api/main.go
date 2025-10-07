package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)

func randomTemperature() float64 {
	return rand.Float64()*30 + 10
}

func handleTemperature(w http.ResponseWriter, r *http.Request) {
	location := r.URL.Query().Get("location")
	sensorId := r.URL.Query().Get("sensorId")
	if location == "" && sensorId == "" {
		http.Error(w, "Location or sensorId is required.", http.StatusBadRequest)
		return
	}

	if location != "" {
		switch location {
		case "Living Room":
			sensorId = "1"
		case "Bedroom":
			sensorId = "2"
		case "Kitchen":
			sensorId = "3"
		default:
			sensorId = "0"
		}
	}

	if sensorId != "" {
		switch sensorId {
		case "1":
			location = "Living Room"
		case "2":
			location = "Bedroom"
		case "3":
			location = "Kitchen"
		default:
			location = "Unknown"
		}
	}

	if location == "Unknown" || sensorId == "0" {
		http.Error(w, "Location or sensorId is unknown.", http.StatusBadRequest)
		return
	}

	temp := fmt.Sprintf("%.2f°C", randomTemperature())
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"location": "%s", "sensorId": "%s", "temperature": %s}`, location, sensorId, temp)
}

func main() {
	rand.Seed(int64(time.Now().UnixNano()))
	http.HandleFunc("/temperature", handleTemperature)
	log.Println("Server listening on :8081...")
	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		log.Fatal(err)
	}
}
