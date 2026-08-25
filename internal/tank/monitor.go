package tank

import (
	"context"
	"time"

	"medgas/internal/valve"
)

type Monitor struct {
	Level    *LevelMonitor
	Bank     *valve.ManifoldBank
	Policy   *SwitchBackPolicy
	Seal     *valve.SealMonitor
	Switches int
}

func NewMonitor(level *LevelMonitor, bank *valve.ManifoldBank, policy *SwitchBackPolicy, seal *valve.SealMonitor) *Monitor {
	bank.SetChangeHook(level.OnChangeover)
	return &Monitor{
		Level:  level,
		Bank:   bank,
		Policy: policy,
		Seal:   seal,
	}
}

func (m *Monitor) RecordLevel(tank *Tank, now time.Time) {
	m.Level.Record(tank.Level, tank.Temperature)
	m.Policy.Record(tank.Level)
	if tank.Level <= m.Level.LowThreshold {
		if m.Bank.ActiveManifold() != m.Bank.Backup.ID {
			_ = m.Bank.Changeover(context.Background(), m.Bank.Backup.ID, tank.Level)
			m.Switches++
			m.Seal.RecordSwitch(m.Switches)
		}
		return
	}
	if m.Bank.ActiveManifold() == m.Bank.Backup.ID {
		allowed := m.Policy.ShouldSwitchBack()
		if allowed {
			_ = m.Bank.SwitchBack(context.Background(), allowed)
			m.Switches++
			m.Seal.RecordSwitch(m.Switches)
		}
	}
}
