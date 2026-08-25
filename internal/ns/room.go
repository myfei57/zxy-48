package ns

import "github.com/google/uuid"

type Room struct {
	ID       string
	FloorID  string
	Code     string
	Kind     string
	Beds     int
	Occupied int
}

func NewRoom(code string, kind string, beds int) *Room {
	return &Room{
		ID:   uuid.NewString(),
		Code: code,
		Kind: kind,
		Beds: beds,
	}
}

func (r *Room) SetOccupancy(occupied int) {
	r.Occupied = occupied
}

func (r *Room) FreeBeds() int {
	free := r.Beds - r.Occupied
	if free < 0 {
		return 0
	}
	return free
}
