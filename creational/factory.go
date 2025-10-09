package creational

import "fmt"

func Factory() {
	gunFactory := GunFactory{}
	gun := gunFactory.CreateGun("ak47")
	gun.Fire()
}

// GunFactory is a factory that creates guns
type GunFactory struct{}

func (g *GunFactory) CreateGun(gunType string) IGun {
	switch gunType {
	case "ak47":
		return newAk47()
	case "musket":
		return newMusket()
	default:
		return nil
	}
}

// IGun is a gun that can fire
type IGun interface {
	Fire()
}

// Gun is a gun that can fire
type Gun struct {
	name string
}

func (g *Gun) Fire() {
	fmt.Println(g.name, "is firing")
}

// Ak47 is a gun that shoots an ak47
type Ak47 struct {
	Gun
}

func newAk47() IGun {
	return &Ak47{Gun: Gun{name: "Ak47"}}
}

// Musket is a gun that shoots a musket
type Musket struct {
	Gun
}

func newMusket() IGun {
	return &Musket{Gun: Gun{name: "Musket"}}
}
