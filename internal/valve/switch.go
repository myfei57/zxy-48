package valve

import "context"

type Continuity interface {
	VerifyHold(ctx context.Context, order []string) error
}

type SourceSwitch struct {
	Primary *OutletValve
	Backup  *OutletValve
	Seq     *SequenceLog
	Hold    Continuity
	Order   []string
}

func NewSourceSwitch(primary *OutletValve, backup *OutletValve, seq *SequenceLog, hold Continuity) *SourceSwitch {
	return &SourceSwitch{
		Primary: primary,
		Backup:  backup,
		Seq:     seq,
		Hold:    hold,
		Order:   []string{},
	}
}

func (s *SourceSwitch) SwitchToBackup(ctx context.Context) error {
	// 先开备路再断主路，保证切换期间供气连续，避免麻醉机因供气中断报警。
	if err := s.Backup.OpenOutlet(ctx, 0.4); err != nil {
		return err
	}
	s.Order = append(s.Order, "open-backup")
	if err := s.Hold.VerifyHold(ctx, s.Order); err != nil {
		return err
	}
	if err := s.Primary.CloseOutlet(ctx); err != nil {
		return err
	}
	s.Order = append(s.Order, "close-primary")
	return nil
}

func (s *SourceSwitch) SwitchToPrimary(ctx context.Context) error {
	if err := s.Primary.OpenOutlet(ctx, 0.4); err != nil {
		return err
	}
	s.Order = append(s.Order, "open-primary")
	if err := s.Hold.VerifyHold(ctx, s.Order); err != nil {
		return err
	}
	if err := s.Backup.CloseOutlet(ctx); err != nil {
		return err
	}
	s.Order = append(s.Order, "close-backup")
	return nil
}
