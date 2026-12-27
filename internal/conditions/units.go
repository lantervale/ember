package conditions

import "github.com/lantervale/ember/internal/values"

// InitialUnits are what the relative units of a length stand for on no
// element, for a medium m: the initial font's units, m's or CSS's fallbacks
// off its size, and m's viewport, which the container units stand for too.
func InitialUnits(m Media) *values.Units {
	const em = 16
	u := &values.Units{Em: em, Rem: em}
	in := [...]float64{
		values.UnitEx:  em / 2,
		values.UnitCh:  em / 2,
		values.UnitCap: em,
		values.UnitIc:  em,
		values.UnitLh:  1.2 * em,
	}
	if f := m.Font; f != (FontUnits{}) {
		in = [...]float64{
			values.UnitEx:  float64(f.Ex),
			values.UnitCh:  float64(f.Ch),
			values.UnitCap: float64(f.Cap),
			values.UnitIc:  float64(f.Ic),
			values.UnitLh:  float64(f.Line),
		}
	}
	for i, v := range in {
		u.Rel[i], u.Rel[values.UnitRex+values.RelUnit(i)] = v, v
	}

	w, h := float64(m.Width), float64(m.Height)
	u.Rel[values.UnitVw], u.Rel[values.UnitVh] = w/100, h/100
	u.Rel[values.UnitVmin], u.Rel[values.UnitVmax] = min(w, h)/100, max(w, h)/100
	u.Rel[values.UnitVi], u.Rel[values.UnitVb] = w/100, h/100
	copy(u.Rel[values.UnitCqw:], u.Rel[values.UnitVw:values.UnitVi])

	return u
}
