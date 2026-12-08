package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	_ "github.com/lib/pq"
)

var db *sql.DB

func connectDatabase() {
	var err error

	connectionString := os.Getenv("DATABASE_URL")

	if connectionString == "" {
		connectionString = "host=localhost port=5432 user=sharda_arizonatools dbname=mapup_geofencing sslmode=disable"
	}

	db, err = sql.Open("postgres", connectionString)
	if err != nil {
		panic(err)
	}

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("PostgreSQL connected successfully!")
}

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
	// geofences = append(geofences, geofence)
	// Convert coordinates into JSON for PostgreSQL
	coordinatesJSON, err := json.Marshal(geofence.Coordinates)
	if err != nil {
		http.Error(w, "Failed to process coordinates", http.StatusInternalServerError)
		return
	}

	// Save geofence in PostgreSQL
	_, err = db.Exec(
		`INSERT INTO geofences (id, name, category, coordinates)
     VALUES ($1, $2, $3, $4)`,
		geofence.ID,
		geofence.Name,
		geofence.Category,
		string(coordinatesJSON),
	)

	if err != nil {
		http.Error(w, "Failed to save geofence: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Keep in memory for geofence detection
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
	start := time.Now()

	rows, err := db.Query(
		`SELECT id, name, category, coordinates FROM geofences`,
	)
	if err != nil {
		http.Error(w, "Failed to fetch geofences", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var result []Geofence

	for rows.Next() {
		var geofence Geofence
		var coordinatesJSON []byte

		err := rows.Scan(
			&geofence.ID,
			&geofence.Name,
			&geofence.Category,
			&coordinatesJSON,
		)
		if err != nil {
			http.Error(w, "Failed to read geofence", http.StatusInternalServerError)
			return
		}

		err = json.Unmarshal(coordinatesJSON, &geofence.Coordinates)
		if err != nil {
			http.Error(w, "Failed to decode coordinates", http.StatusInternalServerError)
			return
		}

		result = append(result, geofence)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Failed to read geofences", http.StatusInternalServerError)
		return
	}

	if result == nil {
		result = []Geofence{}
	}

	w.Header().Set("Content-Type", "application/json")

	response := APIResponse{
		Geofences: result,
		TimeNS:    fmt.Sprint(time.Since(start).Nanoseconds()),
	}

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

	_, err = db.Exec(
		`INSERT INTO vehicles (id, name, type)
		 VALUES ($1, $2, $3)`,
		vehicle.ID,
		vehicle.Name,
		vehicle.Type,
	)

	if err != nil {
		http.Error(w, "Failed to save vehicle: "+err.Error(), http.StatusInternalServerError)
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

	rows, err := db.Query(
		`SELECT id, name, type FROM vehicles`,
	)
	if err != nil {
		http.Error(w, "Failed to fetch vehicles", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	result := []Vehicle{}

	for rows.Next() {
		var vehicle Vehicle

		err := rows.Scan(
			&vehicle.ID,
			&vehicle.Name,
			&vehicle.Type,
		)
		if err != nil {
			http.Error(w, "Failed to read vehicles", http.StatusInternalServerError)
			return
		}

		result = append(result, vehicle)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Failed to read vehicles", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"vehicles": result,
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
	// Save vehicle location in PostgreSQL
	_, err = db.Exec(
		`INSERT INTO vehicle_locations (vehicle_id, latitude, longitude)
     VALUES ($1, $2, $3)`,
		location.VehicleID,
		location.Latitude,
		location.Longitude,
	)

	if err != nil {
		http.Error(w, "Failed to save vehicle location: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Keep in memory for existing geofence detection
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

	vehicleID := strings.TrimPrefix(r.URL.Path, "/vehicles/location/")

	if vehicleID == "" {
		http.Error(w, "Vehicle ID is required", http.StatusBadRequest)
		return
	}

	rows, err := db.Query(
		`SELECT vehicle_id, latitude, longitude
		 FROM vehicle_locations
		 WHERE vehicle_id = $1
		 ORDER BY created_at DESC`,
		vehicleID,
	)
	if err != nil {
		http.Error(w, "Failed to fetch vehicle locations", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	history := []VehicleLocation{}

	for rows.Next() {
		var location VehicleLocation

		err := rows.Scan(
			&location.VehicleID,
			&location.Latitude,
			&location.Longitude,
		)
		if err != nil {
			http.Error(w, "Failed to read vehicle locations", http.StatusInternalServerError)
			return
		}

		history = append(history, location)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Failed to read vehicle locations", http.StatusInternalServerError)
		return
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

	_, err = db.Exec(
		`INSERT INTO alert_configs (category, event, enabled)
     VALUES ($1, $2, $3)`,
		config.Category,
		config.Event,
		config.Enabled,
	)

	if err != nil {
		http.Error(w, "Failed to save alert configuration: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Keep in memory for existing alert detection logic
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

	rows, err := db.Query(
		`SELECT id, vehicle_id, geofence_id, event, message, time_ns
		 FROM alerts
		 ORDER BY time_ns DESC`,
	)
	if err != nil {
		http.Error(w, "Failed to fetch alerts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	result := []Alert{}

	for rows.Next() {
		var alert Alert

		err := rows.Scan(
			&alert.ID,
			&alert.VehicleID,
			&alert.GeofenceID,
			&alert.Event,
			&alert.Message,
			&alert.TimeNS,
		)
		if err != nil {
			http.Error(w, "Failed to read alerts", http.StatusInternalServerError)
			return
		}

		result = append(result, alert)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Failed to read alerts", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"alerts":  result,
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
				ID:         fmt.Sprintf("alert_%d", time.Now().UnixNano()),
				VehicleID:  vehicleID,
				GeofenceID: geofence.ID,
				Event:      event,
				Message: fmt.Sprintf(
					"Vehicle %s %s geofence %s",
					vehicleID, event, geofence.Name,
				),
				TimeNS: fmt.Sprint(time.Now().UnixNano()),
			}

			_, err := db.Exec(
				`INSERT INTO alerts (id, vehicle_id, geofence_id, event, message, time_ns)
     VALUES ($1, $2, $3, $4, $5, $6)`,
				alert.ID,
				alert.VehicleID,
				alert.GeofenceID,
				alert.Event,
				alert.Message,
				alert.TimeNS,
			)

			if err != nil {
				fmt.Println("Failed to save alert:", err)
				continue
			}

			alerts = append(alerts, alert)
			broadcastAlert(alert)
		}
	}
}

func recordViolation(vehicleID string, geofence Geofence, event string) {
	violation := Violation{
		ID:         fmt.Sprintf("violation_%d", time.Now().UnixNano()),
		VehicleID:  vehicleID,
		GeofenceID: geofence.ID,
		Event:      event,
		TimeNS:     fmt.Sprint(time.Now().UnixNano()),
	}

	_, err := db.Exec(
		`INSERT INTO violations (id, vehicle_id, geofence_id, event, time_ns)
		 VALUES ($1, $2, $3, $4, $5)`,
		violation.ID,
		violation.VehicleID,
		violation.GeofenceID,
		violation.Event,
		violation.TimeNS,
	)

	if err != nil {
		fmt.Println("Failed to save violation:", err)
		return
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

	// Count matching violations
	var total int

	err = db.QueryRow(
		`SELECT COUNT(*) FROM violations
		 WHERE ($1 = '' OR vehicle_id = $1)
		 AND ($2 = '' OR geofence_id = $2)
		 AND ($3 = '' OR event = $3)`,
		vehicleID, geofenceID, event,
	).Scan(&total)

	if err != nil {
		http.Error(w, "Failed to count violations", http.StatusInternalServerError)
		return
	}

	// Fetch filtered and paginated violations
	rows, err := db.Query(
		`SELECT id, vehicle_id, geofence_id, event, time_ns
		 FROM violations
		 WHERE ($1 = '' OR vehicle_id = $1)
		 AND ($2 = '' OR geofence_id = $2)
		 AND ($3 = '' OR event = $3)
		 ORDER BY time_ns DESC
		 LIMIT $4 OFFSET $5`,
		vehicleID, geofenceID, event, limit, (page-1)*limit,
	)

	if err != nil {
		http.Error(w, "Failed to fetch violations", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	result := []Violation{}

	for rows.Next() {
		var violation Violation

		err := rows.Scan(
			&violation.ID,
			&violation.VehicleID,
			&violation.GeofenceID,
			&violation.Event,
			&violation.TimeNS,
		)

		if err != nil {
			http.Error(w, "Failed to read violations", http.StatusInternalServerError)
			return
		}

		result = append(result, violation)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Failed to read violations", http.StatusInternalServerError)
		return
	}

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
		w.Header().Set("Access-Control-Allow-Origin", "*")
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

	rows, err := db.Query(
		`SELECT vehicle_id, latitude, longitude
		 FROM vehicle_locations
		 ORDER BY created_at DESC`,
	)
	if err != nil {
		http.Error(w, "Failed to fetch vehicle locations", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	result := []VehicleLocation{}

	for rows.Next() {
		var location VehicleLocation

		err := rows.Scan(
			&location.VehicleID,
			&location.Latitude,
			&location.Longitude,
		)
		if err != nil {
			http.Error(w, "Failed to read vehicle locations", http.StatusInternalServerError)
			return
		}

		result = append(result, location)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Failed to read vehicle locations", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"locations": result,
		"time_ns":   fmt.Sprint(time.Since(start).Nanoseconds()),
	}

	json.NewEncoder(w).Encode(response)
}

func loadGeofencesFromDB() {
	rows, err := db.Query(
		`SELECT id, name, category, coordinates FROM geofences`,
	)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	geofences = []Geofence{}

	for rows.Next() {
		var geofence Geofence
		var coordinatesJSON []byte

		err := rows.Scan(
			&geofence.ID,
			&geofence.Name,
			&geofence.Category,
			&coordinatesJSON,
		)
		if err != nil {
			panic(err)
		}

		err = json.Unmarshal(coordinatesJSON, &geofence.Coordinates)
		if err != nil {
			panic(err)
		}

		geofences = append(geofences, geofence)
	}

	if err := rows.Err(); err != nil {
		panic(err)
	}

	fmt.Println("Geofences loaded:", len(geofences))
}

func loadAlertConfigsFromDB() {
	rows, err := db.Query(
		`SELECT category, event, enabled FROM alert_configs`,
	)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	alertConfigs = []AlertConfig{}

	for rows.Next() {
		var config AlertConfig

		err := rows.Scan(
			&config.Category,
			&config.Event,
			&config.Enabled,
		)
		if err != nil {
			panic(err)
		}

		alertConfigs = append(alertConfigs, config)
	}

	if err := rows.Err(); err != nil {
		panic(err)
	}

	fmt.Println("Alert configurations loaded:", len(alertConfigs))
}

func main() {
	connectDatabase()
	loadGeofencesFromDB()
	loadAlertConfigsFromDB()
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
