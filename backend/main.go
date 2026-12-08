package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// Geofence represents one geofence record
type Geofence struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Category    string      `json:"category"`
	Coordinates [][]float64 `json:"coordinates"`
}

// Temporary in-memory storage
// var geofences []Geofence
var geofences = []Geofence{}

// Store violation history
var violations = []Violation{}

// APIResponse represents the API response
type APIResponse struct {
	Geofences []Geofence `json:"geofences"`
	TimeNS    string     `json:"time_ns"`
}

func createGeofence(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// Accept only POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Create an empty Geofence variable
	var geofence Geofence

	// Convert incoming JSON into the Go struct
	err := json.NewDecoder(r.Body).Decode(&geofence)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// // Validate geofence
	// if !validateGeofence(geofence) {
	// 	http.Error(w, "Invalid geofence data", http.StatusBadRequest)
	// 	return
	// }
	// Validate geofence details and polygon coordinates
	if !validateGeofence(geofence) || !validateCoordinates(geofence.Coordinates) {
		http.Error(w, "Invalid geofence data", http.StatusBadRequest)
		return
	}

	// Save only valid geofences
	geofences = append(geofences, geofence)

	// if !validateGeofence(geofence) {
	// 	http.Error(w, "Invalid geofence data", http.StatusBadRequest)
	// 	return
	// }
	// // Save geofence in memory
	// geofences = append(geofences, geofence)

	// Prepare response
	response := map[string]interface{}{
		"message": "Geofence created successfully",
		"data":    geofence,
		"time_ns": fmt.Sprint(time.Since(start).Nanoseconds()),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GET /geofences
func getGeofences(w http.ResponseWriter, r *http.Request) {

	// Start measuring execution time
	start := time.Now()

	// Accept only GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Sample geofence data
	// geofences := []Geofence{
	// 	{
	// 		ID:       "geo_123",
	// 		Name:     "Airport Restricted Zone",
	// 		Category: "restricted_zone",
	// 	},
	// }

	// Retrieve saved geofences

	// Calculate execution time in nanoseconds
	elapsed := time.Since(start).Nanoseconds()

	// Prepare JSON response
	response := APIResponse{
		Geofences: geofences,
		TimeNS:    fmt.Sprint(elapsed),
	}

	// Set JSON response header
	w.Header().Set("Content-Type", "application/json")

	// Send JSON response
	json.NewEncoder(w).Encode(response)
}

// Vehicle represents a registered vehicle
type Vehicle struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// Temporary vehicle storage
var vehicles = []Vehicle{}

// VehicleLocation represents a vehicle's location
type VehicleLocation struct {
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// AlertConfig represents alert settings
type AlertConfig struct {
	Category string `json:"category"`
	Event    string `json:"event"`
	Enabled  bool   `json:"enabled"`
}

var vehicleLocations = []VehicleLocation{}

// Store previous geofence status for each vehicle
var vehicleGeofenceStatus = map[string]bool{}

// Store alert configurations
var alertConfigs = []AlertConfig{}

// Store generated alerts
var alerts = []Alert{}

// WebSocket connection upgrader
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Store active WebSocket clients
var clients = make(map[*websocket.Conn]bool)

// Broadcast message to connected clients
func broadcastAlert(message interface{}) {
	for client := range clients {
		err := client.WriteJSON(message)
		if err != nil {
			client.Close()
			delete(clients, client)
		}
	}
}

// WebSocket handler
func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("WebSocket error:", err)
		return
	}

	clients[conn] = true
	fmt.Println("WebSocket client connected")

	defer func() {
		delete(clients, conn)
		conn.Close()
		fmt.Println("WebSocket client disconnected")
	}()

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

// Alert represents a generated notification
type Alert struct {
	ID         string `json:"id"`
	VehicleID  string `json:"vehicle_id"`
	GeofenceID string `json:"geofence_id"`
	Event      string `json:"event"`
	Message    string `json:"message"`
	TimeNS     string `json:"time_ns"`
}

// Violation represents a vehicle violation record
type Violation struct {
	ID         string `json:"id"`
	VehicleID  string `json:"vehicle_id"`
	GeofenceID string `json:"geofence_id"`
	Event      string `json:"event"`
	TimeNS     string `json:"time_ns"`
}

func validateGeofence(g Geofence) bool {

	// Check required fields
	if g.ID == "" || g.Name == "" {
		return false
	}

	// Check allowed categories
	validCategories := map[string]bool{
		"delivery_zone":   true,
		"restricted_zone": true,
		"toll_zone":       true,
		"customer_area":   true,
	}

	return validCategories[g.Category]
}

func createVehicle(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	var vehicle Vehicle

	err := json.NewDecoder(r.Body).Decode(&vehicle)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if vehicle.ID == "" || vehicle.Name == "" || vehicle.Type == "" {
		http.Error(w, "All vehicle fields are required", http.StatusBadRequest)
		return
	}

	vehicles = append(vehicles, vehicle)

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"message": "Vehicle registered successfully",
		"data":    vehicle,
		"time_ns": fmt.Sprint(time.Since(start).Nanoseconds()),
	}

	json.NewEncoder(w).Encode(response)
}

func getVehicles(w http.ResponseWriter, _ *http.Request) {
	start := time.Now()

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"vehicles": vehicles,
		"time_ns":  fmt.Sprint(time.Since(start).Nanoseconds()),
	}

	json.NewEncoder(w).Encode(response)
}

func updateVehicleLocation(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	var location VehicleLocation

	err := json.NewDecoder(r.Body).Decode(&location)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if location.VehicleID == "" {
		http.Error(w, "Vehicle ID is required", http.StatusBadRequest)
		return
	}

	if location.Latitude < -90 || location.Latitude > 90 ||
		location.Longitude < -180 || location.Longitude > 180 {
		http.Error(w, "Invalid coordinates", http.StatusBadRequest)
		return
	}

	// Save vehicle location
	vehicleLocations = append(vehicleLocations, location)

	// Detect geofence entry and exit
	events := detectGeofenceEvents(
		location.VehicleID,
		location.Latitude,
		location.Longitude,
	)

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"message": "Vehicle location updated successfully",
		"data":    location,
		"events":  events,
		"time_ns": fmt.Sprint(time.Since(start).Nanoseconds()),
	}

	json.NewEncoder(w).Encode(response)
}

func getVehicleLocation(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	// Extract vehicle ID from URL
	vehicleID := strings.TrimPrefix(r.URL.Path, "/vehicles/location/")

	if vehicleID == "" {
		http.Error(w, "Vehicle ID is required", http.StatusBadRequest)
		return
	}

	// Find locations belonging to this vehicle
	var history []VehicleLocation

	for _, location := range vehicleLocations {
		if location.VehicleID == vehicleID {
			history = append(history, location)
		}
	}

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"vehicle_id": vehicleID,
		"locations":  history,
		"time_ns":    fmt.Sprint(time.Since(start).Nanoseconds()),
	}

	json.NewEncoder(w).Encode(response)
}

func validateCoordinates(coords [][]float64) bool {

	// Polygon needs at least 4 points
	if len(coords) < 4 {
		return false
	}

	// Validate every coordinate
	for _, point := range coords {

		// Each point must contain latitude and longitude
		if len(point) != 2 {
			return false
		}

		lat := point[0]
		long := point[1]

		// Check latitude
		if lat < -90 || lat > 90 {
			return false
		}

		// Check longitude
		if long < -180 || long > 180 {
			return false
		}
	}

	// First and last coordinates must match
	first := coords[0]
	last := coords[len(coords)-1]

	if first[0] != last[0] || first[1] != last[1] {
		return false
	}

	return true
}

func isPointInsidePolygon(lat, long float64, polygon [][]float64) bool {

	inside := false

	j := len(polygon) - 1

	for i := 0; i < len(polygon); i++ {

		lat1 := polygon[i][0]
		long1 := polygon[i][1]

		lat2 := polygon[j][0]
		long2 := polygon[j][1]

		intersects := ((long1 > long) != (long2 > long)) &&
			(lat < (lat2-lat1)*(long-long1)/(long2-long1)+lat1)

		if intersects {
			inside = !inside
		}

		j = i
	}

	return inside
}

func detectGeofenceEvents(vehicleID string, lat, long float64) []string {

	var events []string

	for _, geofence := range geofences {

		inside := isPointInsidePolygon(lat, long, geofence.Coordinates)

		key := vehicleID + "_" + geofence.ID

		previousStatus, exists := vehicleGeofenceStatus[key]

		if !exists {
			vehicleGeofenceStatus[key] = inside

			if inside {
				events = append(events, "ENTER")
				generateAlert(vehicleID, geofence, "ENTER")
				recordViolation(vehicleID, geofence, "ENTER")
			}

			continue
		}

		if !previousStatus && inside {
			events = append(events, "ENTER")
			generateAlert(vehicleID, geofence, "ENTER")
			recordViolation(vehicleID, geofence, "ENTER")
		}

		if previousStatus && !inside {
			events = append(events, "EXIT")
			generateAlert(vehicleID, geofence, "EXIT")
			recordViolation(vehicleID, geofence, "EXIT")
		}

		vehicleGeofenceStatus[key] = inside
	}

	return events
}

func configureAlert(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	var config AlertConfig

	err := json.NewDecoder(r.Body).Decode(&config)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if config.Category == "" || config.Event == "" {
		http.Error(w, "Category and event are required", http.StatusBadRequest)
		return
	}

	if config.Event != "ENTER" && config.Event != "EXIT" {
		http.Error(w, "Event must be ENTER or EXIT", http.StatusBadRequest)
		return
	}

	alertConfigs = append(alertConfigs, config)

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"message": "Alert configuration saved successfully",
		"data":    config,
		"time_ns": fmt.Sprint(time.Since(start).Nanoseconds()),
	}

	json.NewEncoder(w).Encode(response)
}

func getAlerts(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"alerts":  alerts,
		"time_ns": fmt.Sprint(time.Since(start).Nanoseconds()),
	}

	json.NewEncoder(w).Encode(response)
}

func generateAlert(vehicleID string, geofence Geofence, event string) {
	for _, config := range alertConfigs {
		if config.Category == geofence.Category &&
			config.Event == event &&
			config.Enabled {

			alert := Alert{
				ID:         fmt.Sprintf("alert_%d", len(alerts)+1),
				VehicleID:  vehicleID,
				GeofenceID: geofence.ID,
				Event:      event,
				Message: fmt.Sprintf(
					"Vehicle %s %s geofence %s",
					vehicleID, event, geofence.Name,
				),
				TimeNS: fmt.Sprint(time.Now().UnixNano()),
			}

			alerts = append(alerts, alert)
			broadcastAlert(alert)
		}
	}
}

func recordViolation(vehicleID string, geofence Geofence, event string) {
	violation := Violation{
		ID:         fmt.Sprintf("violation_%d", len(violations)+1),
		VehicleID:  vehicleID,
		GeofenceID: geofence.ID,
		Event:      event,
		TimeNS:     fmt.Sprint(time.Now().UnixNano()),
	}

	violations = append(violations, violation)
}

func getViolationHistory(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	query := r.URL.Query()

	vehicleID := query.Get("vehicle_id")
	geofenceID := query.Get("geofence_id")
	event := query.Get("event")

	page, err := strconv.Atoi(query.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(query.Get("limit"))
	if err != nil || limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	// Apply filters
	filtered := []Violation{}

	for _, v := range violations {
		if vehicleID != "" && v.VehicleID != vehicleID {
			continue
		}
		if geofenceID != "" && v.GeofenceID != geofenceID {
			continue
		}
		if event != "" && v.Event != event {
			continue
		}

		filtered = append(filtered, v)
	}

	total := len(filtered)

	// Apply pagination
	startIndex := (page - 1) * limit
	endIndex := startIndex + limit

	if startIndex > total {
		startIndex = total
	}
	if endIndex > total {
		endIndex = total
	}

	result := filtered[startIndex:endIndex]

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"violations": result,
		"total":      total,
		"page":       page,
		"limit":      limit,
		"time_ns":    fmt.Sprint(time.Since(start).Nanoseconds()),
	}

	json.NewEncoder(w).Encode(response)
}

func testGeofence() {
	polygon := [][]float64{
		{22.5720, 88.3630},
		{22.5740, 88.3630},
		{22.5740, 88.3650},
		{22.5720, 88.3650},
		{22.5720, 88.3630},
	}

	inside := isPointInsidePolygon(22.5730, 88.3640, polygon)

	fmt.Println("Vehicle inside geofence:", inside)
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func getAllVehicleLocations(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"locations": vehicleLocations,
		"time_ns":   fmt.Sprint(time.Since(start).Nanoseconds()),
	}

	json.NewEncoder(w).Encode(response)
}

func main() {

	testGeofence()
	// Register Geofence API
	http.HandleFunc("/geofences", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodPost {
			createGeofence(w, r)
			return
		}

		if r.Method == http.MethodGet {
			getGeofences(w, r)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	// Register Vehicle API
	http.HandleFunc("/vehicles", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodPost {
			createVehicle(w, r)
			return
		}

		if r.Method == http.MethodGet {
			getVehicles(w, r)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})
	//Register the route
	http.HandleFunc("/vehicles/location", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			updateVehicleLocation(w, r)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	// Register the GET route
	http.HandleFunc("/vehicles/location/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			getVehicleLocation(w, r)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	http.HandleFunc("/alerts/configure", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			configureAlert(w, r)
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	http.HandleFunc("/alerts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			getAlerts(w, r)
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	http.HandleFunc("/ws/alerts", handleWebSocket)

	http.HandleFunc("/violations/history", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			getViolationHistory(w, r)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	http.HandleFunc("/vehicles/locations", getAllVehicleLocations)
	// Start server AFTER registering routes
	fmt.Println("Server running on port 8080")
	err := http.ListenAndServe(":8080", enableCORS(http.DefaultServeMux))
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
