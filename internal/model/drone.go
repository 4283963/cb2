package model

import (
	"time"
)

type TelemetryRequest struct {
	DroneID     string  `json:"drone_id" validate:"required"`
	Latitude    float64 `json:"latitude" validate:"required,latitude"`
	Longitude   float64 `json:"longitude" validate:"required,longitude"`
	Altitude    float64 `json:"altitude" validate:"required,gte=0"`
	BatteryPct  float64 `json:"battery_pct" validate:"required,gte=0,lte=100"`
	Timestamp   int64   `json:"timestamp"`
}

type DroneState struct {
	DroneID     string
	Latitude    float64
	Longitude   float64
	Altitude    float64
	BatteryPct  float64
	LastUpdate  time.Time
	GridKey     string
}

type CollisionAlert struct {
	ID              string    `bson:"_id,omitempty"`
	DroneID1        string    `bson:"drone_id_1"`
	DroneID2        string    `bson:"drone_id_2"`
	Distance        float64   `bson:"distance"`
	Latitude1       float64   `bson:"latitude_1"`
	Longitude1      float64   `bson:"longitude_1"`
	Altitude1       float64   `bson:"altitude_1"`
	Latitude2       float64   `bson:"latitude_2"`
	Longitude2      float64   `bson:"longitude_2"`
	Altitude2       float64   `bson:"altitude_2"`
	Timestamp       time.Time `bson:"timestamp"`
	SafetyThreshold float64   `bson:"safety_threshold"`
	Status          string    `bson:"status"`
}

type TelemetryRecord struct {
	ID         string    `bson:"_id,omitempty"`
	DroneID    string    `bson:"drone_id"`
	Latitude   float64   `bson:"latitude"`
	Longitude  float64   `bson:"longitude"`
	Altitude   float64   `bson:"altitude"`
	BatteryPct float64   `bson:"battery_pct"`
	Timestamp  time.Time `bson:"timestamp"`
	GridKey    string    `bson:"grid_key"`
}

type GridCell struct {
	Key     string
	Drones  map[string]*DroneState
}
