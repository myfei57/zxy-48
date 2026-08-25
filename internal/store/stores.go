package store

type Stores struct {
	Files   *FileStore
	Order   *OrderLog
	Zero    *ZeroStore
	Ledger  *LedgerStore
	Density *DensityStore
	Tanks   *TankStore
	Pipes   *PipeStore
	Quotas  *QuotaStore
	Audit   *AuditStore
}

func NewStores(dir string, referenceDensity float64) (*Stores, error) {
	files, err := NewFileStore(dir)
	if err != nil {
		return nil, err
	}
	order := NewOrderLog()
	tanks, err := NewTankStore(files, order)
	if err != nil {
		return nil, err
	}
	ledger, err := NewLedgerStore(files, tanks, order)
	if err != nil {
		return nil, err
	}
	zero, err := NewZeroStore(files)
	if err != nil {
		return nil, err
	}
	density, err := NewDensityStore(files, referenceDensity)
	if err != nil {
		return nil, err
	}
	pipes, err := NewPipeStore(files)
	if err != nil {
		return nil, err
	}
	quotas, err := NewQuotaStore(files)
	if err != nil {
		return nil, err
	}
	auditStore, err := NewAuditStore(files, 2000)
	if err != nil {
		return nil, err
	}
	return &Stores{
		Files:   files,
		Order:   order,
		Zero:    zero,
		Ledger:  ledger,
		Density: density,
		Tanks:   tanks,
		Pipes:   pipes,
		Quotas:  quotas,
		Audit:   auditStore,
	}, nil
}
