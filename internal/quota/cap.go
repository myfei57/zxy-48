package quota

type CapPolicy struct {
	Cap float64
}

func NewCapPolicy(cap float64) *CapPolicy {
	return &CapPolicy{Cap: cap}
}

func (p *CapPolicy) EffectiveLimit(base float64) float64 {
	if p.Cap > 0 && base > p.Cap {
		return p.Cap
	}
	return base
}
