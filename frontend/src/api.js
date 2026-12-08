
const API_URL = "https://mapup-geofencing-backend-fphg.onrender.com";

export async function getGeofences() {
  const response = await fetch(`${API_URL}/geofences`);

  if (!response.ok) {
    throw new Error("Failed to fetch geofences");
  }

  return response.json();
}

export async function getVehicles() {
  const response = await fetch(`${API_URL}/vehicles`);

  if (!response.ok) {
    throw new Error("Failed to fetch vehicles");
  }

  return response.json();
}

export async function getAlerts() {
  const response = await fetch(`${API_URL}/alerts`);

  if (!response.ok) {
    throw new Error("Failed to fetch alerts");
  }

  return response.json();
}

export async function getViolationHistory() {
  const response = await fetch(`${API_URL}/violations/history`);

  if (!response.ok) {
    throw new Error("Failed to fetch violation history");
  }

  return response.json();
}
