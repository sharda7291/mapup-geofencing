
import { useEffect, useState } from "react";

import {
  MapContainer,
  TileLayer,
  Polygon,
  Marker,
  Popup,
} from "react-leaflet";

import "leaflet/dist/leaflet.css";

function MapView() {
  const [geofences, setGeofences] = useState([]);
  const [locations, setLocations] = useState([]);

  const position = [22.5726, 88.3639];

  
useEffect(() => {
  async function loadMapData() {
    try {
      const [geoResponse, locationResponse] = await Promise.all([
        fetch("https://mapup-geofencing-backend-fphg.onrender.com/geofences"),
        fetch("https://mapup-geofencing-backend-fphg.onrender.com/vehicles/locations"),
      ]);

      if (!geoResponse.ok || !locationResponse.ok) {
        throw new Error("Failed to load map data");
      }

      const geoData = await geoResponse.json();
      const locationData = await locationResponse.json();

      setGeofences(geoData.geofences || []);
      setLocations(locationData.locations || []);
    } catch (error) {
      console.error("Map loading error:", error);
    }
  }

  loadMapData();

  const interval = setInterval(loadMapData, 5000);

  return () => clearInterval(interval);
}, []);

const latestLocations = Object.values(
  locations.reduce((latest, vehicle) => {
    latest[vehicle.vehicle_id] = vehicle;
    return latest;
  }, {})
);
  return (
    <MapContainer
      center={position}
      zoom={13}
      style={{ height: "400px", width: "100%" }}
    >
      <TileLayer
        attribution="&copy; OpenStreetMap contributors"
        url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
      />

      {/* Display geofence polygons */}
      {geofences.map((geofence) => (
        <Polygon
          key={geofence.id}
          positions={geofence.coordinates}
          pathOptions={{
            color:
              geofence.category === "restricted_zone"
                ? "red"
                : geofence.category === "delivery_zone"
                ? "green"
                : "blue",
            fillOpacity: 0.25,
          }}
        >
          <Popup>
            <strong>{geofence.name}</strong>
            <br />
            Category: {geofence.category}
          </Popup>
        </Polygon>
      ))}

      {/* Display vehicle markers */}
     {latestLocations.map((vehicle) => (
        <Marker
          key={vehicle.vehicle_id}
          position={[vehicle.latitude, vehicle.longitude]}
        >
          <Popup>
            <strong>Vehicle: {vehicle.vehicle_id}</strong>
            <br />
            Latitude: {vehicle.latitude}
            <br />
            Longitude: {vehicle.longitude}
          </Popup>
        </Marker>
      ))}
    </MapContainer>
  );
}

export default MapView;
