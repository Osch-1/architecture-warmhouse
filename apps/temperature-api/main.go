package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// Маппинг location -> sensor_id
var locationToSensor = map[string]string{
	"Living Room": "1",
	"Bedroom":     "2",
	"Kitchen":     "3",
	"Bathroom":    "4",
	"Garage":      "5",
}

// Маппинг sensor_id -> location
var sensorToLocation = map[string]string{
	"1": "Living Room",
	"2": "Bedroom",
	"3": "Kitchen",
	"4": "Bathroom",
	"5": "Garage",
}

// TemperatureResponse представляет ответ API
type TemperatureResponse struct {
	Value       float64 `json:"value"`
	Unit        string  `json:"unit"`
	Timestamp   string  `json:"timestamp"`
	Location    string  `json:"location"`
	Status      string  `json:"status"`
	SensorID    string  `json:"sensor_id"`
	SensorType  string  `json:"sensor_type"`
	Description string  `json:"description"`
}

// HealthResponse представляет ответ health check
type HealthResponse struct {
	Status string `json:"status"`
}

func generateTemperature(location string) float64 {
	// Базовые температуры для разных локаций
	baseTemps := map[string]struct {
		min float64
		max float64
	}{
		"Living Room": {20.0, 24.0},
		"Bedroom":     {18.0, 22.0},
		"Kitchen":     {19.0, 23.0},
		"Bathroom":    {22.0, 26.0},
		"Garage":      {5.0, 15.0},
	}

	var minTemp, maxTemp float64
	if temp, ok := baseTemps[location]; ok {
		minTemp = temp.min
		maxTemp = temp.max
	} else {
		minTemp = 15.0
		maxTemp = 25.0
	}

	// Генерируем случайное значение температуры
	temperature := minTemp + rand.Float64()*(maxTemp-minTemp)
	return float64(int(temperature*10)) / 10.0 // Округляем до 1 знака после запятой
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	response := HealthResponse{
		Status: "ok",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func getTemperatureHandler(w http.ResponseWriter, r *http.Request) {
	location := r.URL.Query().Get("location")
	sensorID := r.URL.Query().Get("sensorId")

	// Если не указана локация, используем sensor_id
	if location == "" && sensorID != "" {
		location = sensorToLocation[sensorID]
		if location == "" {
			location = "Unknown"
		}
	}

	// Если не указан sensor_id, используем локацию
	if sensorID == "" && location != "" {
		sensorID = locationToSensor[location]
		if sensorID == "" {
			sensorID = "0"
		}
	}

	// Если ничего не указано, используем дефолтные значения
	if location == "" {
		location = "Unknown"
	}
	if sensorID == "" {
		sensorID = "0"
	}

	temperature := generateTemperature(location)
	timestamp := time.Now().UTC().Format(time.RFC3339)

	response := TemperatureResponse{
		Value:       temperature,
		Unit:        "°C",
		Timestamp:   timestamp,
		Location:    location,
		Status:      "active",
		SensorID:    sensorID,
		SensorType:  "temperature",
		Description: fmt.Sprintf("Temperature reading from %s", location),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func getTemperatureBySensorIDHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sensorID := vars["sensor_id"]

	location := sensorToLocation[sensorID]
	if location == "" {
		location = "Unknown"
	}

	temperature := generateTemperature(location)
	timestamp := time.Now().UTC().Format(time.RFC3339)

	response := TemperatureResponse{
		Value:       temperature,
		Unit:        "°C",
		Timestamp:   timestamp,
		Location:    location,
		Status:      "active",
		SensorID:    sensorID,
		SensorType:  "temperature",
		Description: fmt.Sprintf("Temperature reading from %s", location),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	// Инициализируем генератор случайных чисел
	rand.Seed(time.Now().UnixNano())

	router := mux.NewRouter()

	// Health check endpoint
	router.HandleFunc("/health", healthHandler).Methods("GET")

	// Temperature endpoints
	router.HandleFunc("/temperature", getTemperatureHandler).Methods("GET")
	router.HandleFunc("/temperature/{sensor_id}", getTemperatureBySensorIDHandler).Methods("GET")

	// CORS middleware
	corsMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}

	handler := corsMiddleware(router)

	port := ":8081"
	log.Printf("Temperature API server starting on port %s", port)
	log.Fatal(http.ListenAndServe(port, handler))
}
