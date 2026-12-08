
# MapUp Geofencing System

## Overview
A geofencing application built using Go, React, PostgreSQL, WebSockets and Docker.

## Technologies
- Backend: Go
- Frontend: React, Vite, Ant Design, Leaflet
- Database: PostgreSQL
- Real-time alerts: WebSockets
- Containerization: Docker and Docker Compose

## Requirements
- Docker Desktop
- Docker Compose

## Run with Docker

From the project root, execute:

```bash
docker compose build
docker compose up -d
```

## Application URLs

- Frontend: http://localhost:3000
- Backend: http://localhost:8080
- PostgreSQL: localhost:5433

## Stop the application

```bash
docker compose down
```

## Stop and remove database data

```bash
docker compose down -v
```

## Features
- Create and view geofences
- Register vehicles
- Update vehicle locations
- Detect ENTER and EXIT events
- Configure alerts
- Receive real-time alerts through WebSockets
- View and filter violation history
- Store application data in PostgreSQL
