package ns

import "github.com/google/uuid"

type Floor struct {
	ID         string
	BuildingID string
	Code       string
	Rooms      []*Room
}

func NewFloor(code string) *Floor {
	return &Floor{
		ID:    uuid.NewString(),
		Code:  code,
		Rooms: []*Room{},
	}
}

func (f *Floor) AddRoom(room *Room) {
	room.FloorID = f.ID
	f.Rooms = append(f.Rooms, room)
}
