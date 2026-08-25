package ns

import "github.com/google/uuid"

type Building struct {
	ID      string
	Code    string
	Name    string
	Address string
	Floors  []*Floor
}

func NewBuilding(code string, name string, address string) *Building {
	return &Building{
		ID:      uuid.NewString(),
		Code:    code,
		Name:    name,
		Address: address,
		Floors:  []*Floor{},
	}
}

func (b *Building) AddFloor(floor *Floor) {
	floor.BuildingID = b.ID
	b.Floors = append(b.Floors, floor)
}
