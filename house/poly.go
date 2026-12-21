package house

import "github.com/go-gl/mathgl/mgl32"

// poly is a convex polygon with its vertices in clockwise order.
type poly []mgl32.Vec2

// seg is a directed line segment.
type seg struct {
	a, b mgl32.Vec2
}

// side is positive if v is to the left of s, negative if it is to the right and
// zero if it is on the line through s.
func (s seg) side(v mgl32.Vec2) float32 {
	ray := s.b.Sub(s.a)
	v = v.Sub(s.a)
	return ray.X()*v.Y() - ray.Y()*v.X()
}

// isect returns the point where the lines through s and t cross.
func (s seg) isect(t seg) mgl32.Vec2 {
	vy := t.b.Y() - t.a.Y()
	vx := t.a.X() - t.b.X()
	ray := s.b.Sub(s.a)
	n := (t.a.X()-s.a.X())*vy + (t.a.Y()-s.a.Y())*vx
	d := ray.X()*vy + ray.Y()*vx
	return s.a.Add(ray.Mul(n / d))
}

// clip returns the part of p that is to the right of every one of the edges.
func (p poly) clip(edges ...seg) poly {
	for _, edge := range edges {
		var kept poly
		inside := false
		for i, v := range p {
			prev := p[(i+len(p)-1)%len(p)]
			side, prevSide := edge.side(v), edge.side(prev)
			if side < 0 && prevSide > 0 || side > 0 && prevSide < 0 {
				kept = append(kept, seg{prev, v}.isect(edge))
			}
			if side <= 0 {
				kept = append(kept, v)
			}
			inside = inside || side < 0
		}
		if !inside {
			return nil
		}
		p = kept
	}
	return p
}
