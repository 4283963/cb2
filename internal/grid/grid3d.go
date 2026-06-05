package grid

import (
	"fmt"
	"math"
	"sync"

	"drone-avoidance-gateway/internal/config"
	"drone-avoidance-gateway/internal/model"
)

type Grid3D struct {
	cells        map[string]*model.GridCell
	cellSize     float64
	mu           sync.RWMutex
	droneToCell  map[string]string
}

func NewGrid3D(cfg *config.CollisionConfig) *Grid3D {
	return &Grid3D{
		cells:       make(map[string]*model.GridCell),
		cellSize:    cfg.GridCellSizeMeters,
		droneToCell: make(map[string]string),
	}
}

func (g *Grid3D) GetCellKey(lat, lon, alt float64) string {
	gridX := int(math.Floor(lon * 111000 / g.cellSize))
	gridY := int(math.Floor(lat * 111000 / g.cellSize))
	gridZ := int(math.Floor(alt / g.cellSize))
	return fmt.Sprintf("%d:%d:%d", gridX, gridY, gridZ)
}

func (g *Grid3D) AddDrone(drone *model.DroneState) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if oldKey, exists := g.droneToCell[drone.DroneID]; exists {
		if oldKey == drone.GridKey {
			g.cells[oldKey].Drones[drone.DroneID] = drone
			return
		}
		g.removeDroneFromCell(oldKey, drone.DroneID)
	}

	if _, exists := g.cells[drone.GridKey]; !exists {
		g.cells[drone.GridKey] = &model.GridCell{
			Key:    drone.GridKey,
			Drones: make(map[string]*model.DroneState),
		}
	}

	g.cells[drone.GridKey].Drones[drone.DroneID] = drone
	g.droneToCell[drone.DroneID] = drone.GridKey
}

func (g *Grid3D) RemoveDrone(droneID string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if cellKey, exists := g.droneToCell[droneID]; exists {
		g.removeDroneFromCell(cellKey, droneID)
		delete(g.droneToCell, droneID)
	}
}

func (g *Grid3D) removeDroneFromCell(cellKey, droneID string) {
	if cell, exists := g.cells[cellKey]; exists {
		delete(cell.Drones, droneID)
		if len(cell.Drones) == 0 {
			delete(g.cells, cellKey)
		}
	}
}

func (g *Grid3D) GetDrone(droneID string) (*model.DroneState, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	if cellKey, exists := g.droneToCell[droneID]; exists {
		if cell, exists := g.cells[cellKey]; exists {
			if drone, exists := cell.Drones[droneID]; exists {
				return drone, true
			}
		}
	}
	return nil, false
}

func (g *Grid3D) GetNeighboringCells(cellKey string) []*model.GridCell {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var x, y, z int
	fmt.Sscanf(cellKey, "%d:%d:%d", &x, &y, &z)

	var neighbors []*model.GridCell
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			for dz := -1; dz <= 1; dz++ {
				key := fmt.Sprintf("%d:%d:%d", x+dx, y+dy, z+dz)
				if cell, exists := g.cells[key]; exists {
					neighbors = append(neighbors, cell)
				}
			}
		}
	}
	return neighbors
}

func (g *Grid3D) GetDronesInCellAndNeighbors(cellKey string) []*model.DroneState {
	neighbors := g.GetNeighboringCells(cellKey)
	
	var drones []*model.DroneState
	for _, cell := range neighbors {
		for _, drone := range cell.Drones {
			drones = append(drones, drone)
		}
	}
	return drones
}

func (g *Grid3D) GetAllDrones() []*model.DroneState {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var drones []*model.DroneState
	for _, cell := range g.cells {
		for _, drone := range cell.Drones {
			drones = append(drones, drone)
		}
	}
	return drones
}

func (g *Grid3D) GetCellCount() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.cells)
}

func (g *Grid3D) GetDroneCount() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.droneToCell)
}
