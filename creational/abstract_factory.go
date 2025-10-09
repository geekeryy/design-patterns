package creational

import "fmt"

func AbstractFactory() {
	set := GetSportswearSet("Adidas", 43, 180)
	fmt.Println(set.GetShoes().GetLength())
	fmt.Println(set.GetShirt().GetSize())
}

// ISportsFactory
type ISportsFactory interface {
	GetShoes() IShoes
	GetShirt() IShirt
}

// SportsFactory
type SportsFactory struct {
	shoes IShoes
	shirt IShirt
}

func GetSportswearSet(brand string, shoesSize int, shirtSize int) ISportsFactory {
	shoes := IShoes(nil)
	shirt := IShirt(nil)
	switch brand {
	case "Adidas":
		shoes = newAdidasShoes(shoesSize)
		shirt = newAdidasShirt(shirtSize)
	case "Nike":
		shoes = newNikeShoes(shoesSize)
		shirt = newNikeShirt(shirtSize)
	default:
		return nil
	}
	return newSportsFactory(shoes, shirt)

}

func newSportsFactory(shoes IShoes, shirt IShirt) ISportsFactory {
	return &SportsFactory{shoes: shoes, shirt: shirt}
}

func (s *SportsFactory) GetShoes() IShoes {
	return s.shoes
}
func (s *SportsFactory) GetShirt() IShirt {
	return s.shirt
}

// Adidas
type Adidas struct {
	Shirt
	Shoes
}

func newAdidasShoes(i int) IShoes {
	return &Adidas{Shoes: Shoes{length: i}}
}

func newAdidasShirt(i int) IShirt {
	return &Adidas{Shirt: Shirt{size: i}}
}

// Nike
type Nike struct {
	Shirt
	Shoes
}

func newNikeShirt(i int) IShirt {
	return &Nike{Shirt: Shirt{size: i}}
}

func newNikeShoes(i int) IShoes {
	return &Nike{Shoes: Shoes{length: i}}
}

// IShoes
type IShoes interface {
	GetLength() int
}

type Shoes struct {
	length int
}

func (s *Shoes) GetLength() int {
	return s.length
}

// IShirt
type IShirt interface {
	GetSize() int
}

type Shirt struct {
	size int
}

func (s *Shirt) GetSize() int {
	return s.size
}
