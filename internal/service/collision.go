package service

import (
	"math"
	"sync"
	"time"

	"drone-avoidance-gateway/internal/config"
	"drone-avoidance-gateway/internal/grid"
	"drone-avoidance-gateway/internal/model"
	"drone-avoidance-gateway/internal/storage"
)

type CollisionService struct {
	grid           *grid.Grid3D
	redisClient    *storage.RedisClient
	mongoClient    *storage.MongoClient
	safetyDistance float64
	alertMutex     sync.Mutex
	activeAlerts   map[string]*model.CollisionAlert
}

func NewCollisionService(
	cfg *config.CollisionConfig,
	grid *grid.Grid3D,
	redisClient *storage.RedisClient,
	mongoClient *storage.MongoClient,
) *CollisionService {
	return &CollisionService{
		grid:           grid,
		redisClient:    redisClient,
		mongoClient:    mongoClient,
		safetyDistance: cfg.SafetyDistanceMeters,
		activeAlerts:   make(map[string]*model.CollisionAlert),
	}
}

func (s *CollisionService) ProcessTelemetry(req *model.TelemetryRequest) ([]*model.CollisionAlert, error) {
	now := time.Now()
	gridKey := s.grid.GetCellKey(req.Latitude, req.Longitude, req.Altitude)

	droneState := &model.DroneState{
		DroneID:    req.DroneID,
		Latitude:   req.Latitude,
		Longitude:  req.Longitude,
		Altitude:   req.Altitude,
		BatteryPct: req.BatteryPct,
		LastUpdate: now,
		GridKey:    gridKey,
	}

	s.grid.AddDrone(droneState)

	go func() {
		_ = s.redisClient.AddDroneLocation(req.DroneID, req.Latitude, req.Longitude)
	}()

	record := &model.TelemetryRecord{
		DroneID:    req.DroneID,
		Latitude:   req.Latitude,
		Longitude:  req.Longitude,
		Altitude:   req.Altitude,
		BatteryPct: req.BatteryPct,
		Timestamp:  now,
		GridKey:    gridKey,
	}
	go func() {
		_ = s.mongoClient.InsertTelemetry(record)
	}()

	alerts := s.checkCollisions(droneState)

	return alerts, nil
}

func (s *CollisionService) checkCollisions(drone *model.DroneState) []*model.CollisionAlert {
	nearbyDrones := s.grid.GetDronesInCellAndNeighbors(drone.GridKey)
	
	var alerts []*model.CollisionAlert
	now := time.Now()

	for _, other := range nearbyDrones {
		if other.DroneID == drone.DroneID {
			continue
		}

		distance := s.calculate3DDistance(drone, other)

		if distance < s.safetyDistance {
			alertKey := s.getAlertKey(drone.DroneID, other.DroneID)
			
			s.alertMutex.Lock()
			if _, exists := s.activeAlerts[alertKey]; exists {
				s.alertMutex.Unlock()
				continue
			}

			alert := &model.CollisionAlert{
				DroneID1:        drone.DroneID,
				DroneID2:        other.DroneID,
				Distance:        distance,
				Latitude1:       drone.Latitude,
				Longitude1:      drone.Longitude,
				Altitude1:       drone.Altitude,
				Latitude2:       other.Latitude,
				Longitude2:      other.Longitude,
				Altitude2:       other.Altitude,
				Timestamp:       now,
				SafetyThreshold: s.safetyDistance,
				Status:          "active",
			}

			s.activeAlerts[alertKey] = alert
			s.alertMutex.Unlock()

			go func(a *model.CollisionAlert) {
				_ = s.mongoClient.InsertCollisionAlert(a)
			}(alert)

			alerts = append(alerts, alert)
		}
	}

	return alerts
}

func (s *CollisionService) calculate3DDistance(d1, d2 *model.DroneState) float64 {
	earthRadius := 6371000.0

	lat1Rad := d1.Latitude * math.Pi / 180
	lat2Rad := d2.Latitude * math.Pi / 180
	deltaLat := (d2.Latitude - d1.Latitude) * math.Pi / 180
	deltaLon := (d2.Longitude - d1.Longitude) * math.Pi / 180

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
		math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	horizontalDistance := earthRadius * c

	deltaAlt := d2.Altitude - d1.Altitude

	return math.Sqrt(horizontalDistance*horizontalDistance + deltaAlt*deltaAlt)
}

func (s *CollisionService) getAlertKey(droneID1, droneID2 string) string {
	if droneID1 < droneID2 {
		return droneID1 + ":" + droneID2
	}
	return droneID2 + ":" + droneID1
}

func (s *CollisionService) ClearOldAlerts(olderThan time.Duration) {
	s.alertMutex.Lock()
	defer s.alertMutex.Unlock()

	cutoff := time.Now().Add(-olderThan)
	for key, alert := range s.activeAlerts {
		if alert.Timestamp.Before(cutoff) {
			delete(s.activeAlerts, key)
		}
	}
}

func (s *CollisionService) GetActiveAlerts() []*model.CollisionAlert {
	s.alertMutex.Lock()
	defer s.alertMutex.Unlock()

	alerts := make([]*model.CollisionAlert, 0, len(s.activeAlerts))
	for _, alert := range s.activeAlerts {
		alerts = append(alerts, alert)
	}
	return alerts
}

func (s *CollisionService) GetDroneCount() int {
	return s.grid.GetDroneCount()
}

func (s *CollisionService) GetCellCount() int {
	return s.grid.GetCellCount()
}
