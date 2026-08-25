package ward

import "fmt"

type Gate struct{}

func NewGate() *Gate {
	return &Gate{}
}

func (g *Gate) CheckAllowance(requested float64, limit float64, configured float64) error {
	if requested <= 0 {
		return nil
	}
	effective := limit
	if effective <= 0 {
		effective = configured
	}
	if requested > effective {
		return fmt.Errorf("allowance exceeded: requested %v over %v", requested, effective)
	}
	return nil
}
