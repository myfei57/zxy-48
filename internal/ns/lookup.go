package ns

import "fmt"

type Location struct {
	Building *Building
	Floor    *Floor
	Room     *Room
}

func (r *Registry) Resolve(buildingCode string, floorCode string, roomCode string) (Location, error) {
	building, ok := r.ByCode(buildingCode)
	if !ok {
		return Location{}, fmt.Errorf("building %s not found", buildingCode)
	}
	var floor *Floor
	for _, candidate := range building.Floors {
		if candidate.Code == floorCode {
			floor = candidate
			break
		}
	}
	if floor == nil {
		return Location{}, fmt.Errorf("floor %s not found in building %s", floorCode, buildingCode)
	}
	var room *Room
	for _, candidate := range floor.Rooms {
		if candidate.Code == roomCode {
			room = candidate
			break
		}
	}
	if room == nil {
		return Location{}, fmt.Errorf("room %s not found on floor %s", roomCode, floorCode)
	}
	return Location{Building: building, Floor: floor, Room: room}, nil
}
