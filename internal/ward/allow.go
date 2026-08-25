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
	if limit <= 0 {
		return fmt.Errorf("allowance is disabled: limit %v", limit)
	}
	if requested > limit {
		return fmt.Errorf("allowance exceeded: requested %v over %v", requested, limit)
	}
	return nil
}
