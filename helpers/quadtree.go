package helpers

import "math"

const SOFTENING = 1e-6

type Vec2 struct {
	X, Y float64
}

func (a Vec2) Add(b Vec2) Vec2    { return Vec2{a.X + b.X, a.Y + b.Y} }
func (a Vec2) Sub(b Vec2) Vec2    { return Vec2{a.X - b.X, a.Y - b.Y} }
func (a Vec2) Mul(s float64) Vec2 { return Vec2{a.X * s, a.Y * s} }

func (a Vec2) Len() float64 {
	return math.Hypot(a.X, a.Y)
}

type Body struct {
	Pos  Vec2
	Vel  Vec2
	Acc  Vec2
	Mass float64
}

type Bounds struct {
	Min, Max Vec2
}

type QuadNode struct {
	Center   Vec2
	Half     float64 // half-width of square region
	Mass     float64 // aggregated mass
	COM      Vec2    // center of mass
	Body     *Body
	Children [4]*QuadNode
}

func NewRoot(bounds Bounds) *QuadNode {
	c := Vec2{
		X: 0.5 * (bounds.Min.X + bounds.Max.X),
		Y: 0.5 * (bounds.Min.Y + bounds.Max.Y),
	}

	h := math.Max(bounds.Max.X-bounds.Min.X, bounds.Max.Y-bounds.Min.Y) * 0.5

	if h == 0 {
		h = 1.0
	}
	return &QuadNode{Center: c, Half: h}
}

func (q *QuadNode) quadrantFor(p Vec2) int {
	if p.X < q.Center.X {
		if p.Y < q.Center.Y {
			return 2
		}
		return 0
	}

	if p.Y < q.Center.Y {
		return 3
	}

	return 1
}

func ChildrenCenter(parent *QuadNode, idx int) (c Vec2) {
	h := parent.Half * 0.5
	switch idx {
	case 0: // top left
		c = Vec2{parent.Center.X - h, parent.Center.Y + h}
	case 1: // top right
		c = Vec2{parent.Center.X + h, parent.Center.Y + h}
	case 2: // bottom left
		c = Vec2{parent.Center.X - h, parent.Center.Y - h}
	case 3: // bottom right
		c = Vec2{parent.Center.X + h, parent.Center.Y - h}
	}
	return
}

func (q *QuadNode) Insert(b *Body) {
	if q.Body == nil && q.Children[0] == nil && q.Children[1] == nil && q.Children[2] == nil && q.Children[3] == nil {
		// Empty leaf
		q.Body = b
		q.Mass = b.Mass
		q.COM = b.Pos
		return
	}

	// Internal node or leaf with body
	if q.Children[0] == nil {
		for i := 0; i < 4; i++ {
			q.Children[i] = &QuadNode{
				Center: ChildrenCenter(q, i),
				Half:   q.Half * 0.5,
			}
		}
	}

	// If we have a particle stored here, push it down
	if q.Body != nil {
		old := q.Body
		q.Body = nil
		idx := q.quadrantFor(old.Pos)
		q.Children[idx].Insert(old)
	}

	idx := q.quadrantFor(b.Pos)
	q.Children[idx].Insert(b)

	q.updateMass()
}

func (q *QuadNode) updateMass() {
	if q.Children[0] == nil {
		if q.Body != nil {
			q.Mass = q.Body.Mass
			q.COM = q.Body.Pos
		}
		return
	}
	m := 0.0
	com := Vec2{}
	for i := 0; i < 4; i++ {
		c := q.Children[i]
		if c == nil || c.Mass == 0 {
			continue
		}
		m += c.Mass
		com = com.Add(c.COM.Mul(c.Mass))
	}
	if m > 0 {
		q.Mass = m
		q.COM = com.Mul(1.0 / m)
	}
}

func ComputeBounds(bodies []Body) Bounds {
	if len(bodies) == 0 {
		return Bounds{Min: Vec2{-1, -1}, Max: Vec2{1, 1}}
	}
	min := bodies[0].Pos
	max := bodies[0].Pos
	for i := 1; i < len(bodies); i++ {
		p := bodies[i].Pos
		if p.X < min.X {
			min.X = p.X
		}
		if p.Y < min.Y {
			min.Y = p.Y
		}
		if p.X > max.X {
			max.X = p.X
		}
		if p.Y > max.Y {
			max.Y = p.Y
		}
	}

	pad := 1e-3
	min.X -= pad
	min.Y -= pad
	max.X += pad
	max.Y += pad

	return Bounds{Min: min, Max: max}
}

// Force calculation
const G = 1.0 // gravitational constant

func (q *QuadNode) AddForce(b *Body, theta float64) Vec2 {
	if q == nil || q.Mass == 0 || (q.Body == b && q.Children[0] == nil) {
		return Vec2{}
	}

	// distance between body and COM
	dir := q.COM.Sub(b.Pos)
	dist := dir.Len() + SOFTENING

	if q.Children[0] == nil {
		// leaf
		return bhForce(dir, dist, q.Mass)
	}

	s := q.Half * 2
	if s/dist < theta {
		// treat as single body
		return bhForce(dir, dist, q.Mass)
	}

	// otherwise recurse into Children
	acc := Vec2{}
	for i := 0; i < 4; i++ {
		acc = acc.Add(q.Children[i].AddForce(b, theta))
	}
	return acc
}

func bhForce(dir Vec2, dist float64, mass float64) Vec2 {
	f := G * mass / (dist * dist * dist)
	return dir.Mul(f)
}
