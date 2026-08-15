package game

import (
	"bullet-hell/models"
	"math"
)

type QuadTree struct {
	Capacity  int
	Level     int
	Bounds    Rectangle
	Points    []QuadObject
	Nodes     []*QuadTree
	MaxLevels int
}

type Rectangle struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

type QuadObject struct {
	Object interface{}
	Bounds Circle
}

type Circle struct {
	X      float64
	Y      float64
	Radius float64
}

func NewQuadTree(level int, bounds Rectangle, capacity int, maxLevels int) *QuadTree {
	return &QuadTree{
		Level:     level,
		Bounds:    bounds,
		Capacity:  capacity,
		Points:    []QuadObject{},
		Nodes:     []*QuadTree{},
		MaxLevels: maxLevels,
	}
}

func (qt *QuadTree) Clear() {
	qt.Points = []QuadObject{}
	for i := range qt.Nodes {
		if qt.Nodes[i] != nil {
			qt.Nodes[i].Clear()
			qt.Nodes[i] = nil
		}
	}
	qt.Nodes = []*QuadTree{}
}

func (qt *QuadTree) Split() {
	nextLevel := qt.Level + 1
	subWidth := qt.Bounds.Width / 2
	subHeight := qt.Bounds.Height / 2
	x := qt.Bounds.X
	y := qt.Bounds.Y

	qt.Nodes = append(qt.Nodes, NewQuadTree(nextLevel, Rectangle{x + subWidth, y, subWidth, subHeight}, qt.Capacity, qt.MaxLevels))
	qt.Nodes = append(qt.Nodes, NewQuadTree(nextLevel, Rectangle{x, y, subWidth, subHeight}, qt.Capacity, qt.MaxLevels))
	qt.Nodes = append(qt.Nodes, NewQuadTree(nextLevel, Rectangle{x, y + subHeight, subWidth, subHeight}, qt.Capacity, qt.MaxLevels))
	qt.Nodes = append(qt.Nodes, NewQuadTree(nextLevel, Rectangle{x + subWidth, y + subHeight, subWidth, subHeight}, qt.Capacity, qt.MaxLevels))
}

func (qt *QuadTree) GetIndex(circle Circle) int {
	index := -1
	verticalMidpoint := qt.Bounds.X + qt.Bounds.Width/2
	horizontalMidpoint := qt.Bounds.Y + qt.Bounds.Height/2

	topQuadrant := circle.Y-circle.Radius < horizontalMidpoint && circle.Y+circle.Radius < horizontalMidpoint
	bottomQuadrant := circle.Y-circle.Radius > horizontalMidpoint

	if circle.X-circle.Radius < verticalMidpoint && circle.X+circle.Radius < verticalMidpoint {
		if topQuadrant {
			index = 1
		} else if bottomQuadrant {
			index = 2
		}
	} else if circle.X-circle.Radius > verticalMidpoint {
		if topQuadrant {
			index = 0
		} else if bottomQuadrant {
			index = 3
		}
	}

	return index
}

func (qt *QuadTree) Insert(obj QuadObject) bool {
	if !qt.containsCircle(obj.Bounds) {
		return false
	}

	if len(qt.Points) < qt.Capacity {
		qt.Points = append(qt.Points, obj)
		return true
	}

	if qt.Level < qt.MaxLevels {
		if len(qt.Nodes) == 0 {
			qt.Split()
		}

		index := qt.GetIndex(obj.Bounds)
		if index != -1 {
			return qt.Nodes[index].Insert(obj)
		}
	}

	qt.Points = append(qt.Points, obj)
	return true
}

func (qt *QuadTree) Retrieve(results *[]QuadObject, circle Circle) []QuadObject {
	index := qt.GetIndex(circle)
	if index != -1 && len(qt.Nodes) > 0 {
		qt.Nodes[index].Retrieve(results, circle)
	}

	for _, p := range qt.Points {
		*results = append(*results, p)
	}

	return *results
}

func (qt *QuadTree) containsCircle(c Circle) bool {
	return c.X+c.Radius >= qt.Bounds.X &&
		c.X-c.Radius <= qt.Bounds.X+qt.Bounds.Width &&
		c.Y+c.Radius >= qt.Bounds.Y &&
		c.Y-c.Radius <= qt.Bounds.Y+qt.Bounds.Height
}

func CircleCollision(a, b Circle) bool {
	dx := a.X - b.X
	dy := a.Y - b.Y
	distance := dx*dx + dy*dy
	return distance < a.Radius+b.Radius
}

func CircleCollisionWithPos(a models.Vector, aRadius float64, b models.Vector, bRadius float64) bool {
	dx := a.X - b.X
	dy := a.Y - b.Y
	distance := math.Sqrt(dx*dx + dy*dy)
	return distance < aRadius+bRadius
}

func PointToLineDistance(point, lineStart, lineDir models.Vector) float64 {
	ap := point.Sub(lineStart)
	proj := ap.Dot(lineDir)
	if proj < 0 {
		return ap.Length()
	}
	closest := lineStart.Add(lineDir.Mul(proj))
	return point.Sub(closest).Length()
}
