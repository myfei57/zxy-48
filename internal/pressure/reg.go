package pressure

import (
	"context"
	"fmt"

	"medgas/internal/valve"
)

type Regulator struct {
	ID            string
	Name          string
	Setpoint      *Setpoint
	Outlet        *valve.OutletValve
	Sensor        *Sensor
	Seq           *valve.SequenceLog
	Limit         float64
	DefaultTarget float64
}

func NewRegulator(id string, name string, setpoint *Setpoint, outlet *valve.OutletValve, sensor *Sensor, seq *valve.SequenceLog, limit float64, defaultTarget float64) *Regulator {
	return &Regulator{
		ID:            id,
		Name:          name,
		Setpoint:      setpoint,
		Outlet:        outlet,
		Sensor:        sensor,
		Seq:           seq,
		Limit:         limit,
		DefaultTarget: defaultTarget,
	}
}

func (r *Regulator) ApplyTarget(target float64) {
	r.Setpoint.Clear()
	r.Setpoint.Set(target)
	r.DefaultTarget = target
}

func (r *Regulator) Recover(ctx context.Context, linePressure float64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.Setpoint.Set(r.DefaultTarget)
	r.Seq.Append("setpoint", fmt.Sprintf("%v", r.DefaultTarget))
	if err := r.Outlet.OpenOutlet(ctx, r.DefaultTarget); err != nil {
		return err
	}
	r.Sensor.Record(r.Outlet.Peak)
	return nil
}
