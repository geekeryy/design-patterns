package creational

import "fmt"

func Builder() {

	iglooBuilder := NewIglooBuilder()
	directorIgloo := Director{}
	iglooHouse := directorIgloo.Build(iglooBuilder)
	fmt.Println(iglooHouse.String())

	normalBuilder := NewNormalBuilder()
	directorNormal := Director{}
	normalHouse := directorNormal.Build(normalBuilder)
	fmt.Println(normalHouse.String())

}

// Director is a director that builds a house
type Director struct{}

func (d *Director) Build(builder IBuilder) IHouse {
	builder.buildWindow()
	builder.buildDoor()
	builder.buildFloor()
	builder.buildWall()
	builder.buildPool()
	return builder.getResult()
}

// IBuilder is a builder that builds a house
type IBuilder interface {
	buildWindow()
	buildDoor()
	buildFloor()
	buildWall()
	buildPool()
	getResult() IHouse
}

// IHouse is a house that can be built
type IHouse interface {
	String() string
}

// iglooHouse is a house that can be built
type iglooHouse struct {
	window string
	door   string
	floor  string
	wall   string
	pool   string
}

func NewIglooBuilder() IBuilder {
	return &iglooHouse{}
}
func (i *iglooHouse) buildWindow() {
	i.window = "igloo window"
}
func (i *iglooHouse) buildDoor() {
	i.door = "igloo door"
}
func (i *iglooHouse) buildFloor() {
	i.floor = "igloo floor"
}
func (i *iglooHouse) buildWall() {
	i.wall = "igloo wall"
}
func (i *iglooHouse) buildPool() {
	i.pool = "igloo pool"
}
func (i *iglooHouse) getResult() IHouse {
	return i
}
func (i *iglooHouse) String() string {
	return fmt.Sprintf("Window: %s, Door: %s, Floor: %s, Wall: %s, Pool: %s", i.window, i.door, i.floor, i.wall, i.pool)
}

// normalBuilder is a builder that builds a house
type normalBuilder struct {
	window string
	door   string
	floor  string
	wall   string
	pool   string
}

func NewNormalBuilder() IBuilder {
	return &normalBuilder{}
}

func (n *normalBuilder) buildWindow() {
	n.window = "normal window"
}
func (n *normalBuilder) buildDoor() {
	n.door = "normal door"
}
func (n *normalBuilder) buildFloor() {
	n.floor = "normal floor"
}
func (n *normalBuilder) buildWall() {
	n.wall = "normal wall"
}
func (n *normalBuilder) buildPool() {
	n.pool = "normal pool"
}
func (n *normalBuilder) getResult() IHouse {
	return n
}
func (n *normalBuilder) String() string {
	return fmt.Sprintf("Window: %s, Door: %s, Floor: %s, Wall: %s, Pool: %s", n.window, n.door, n.floor, n.wall, n.pool)
}
