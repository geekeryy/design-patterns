package structural

import "fmt"

func Flyweight() {
	dressFactory := DressFactory{
		dresses: make(map[string]Dress),
	}
	dressFactory.AddDress("Modern", &ModernDress{})
	dressFactory.AddDress("Casual", &CasualDress{})

	fmt.Println(dressFactory.NewDress("Modern").GetDress())
	fmt.Println(dressFactory.NewDress("Casual").GetDress())
}

type DressFactory struct {
	dresses map[string]Dress
}

type Dress interface {
	GetDress() string
}

type ModernDress struct {
}

func (d *ModernDress) GetDress() string {
	return "Modern Dress"
}

type CasualDress struct {
}

func (d *CasualDress) GetDress() string {
	return "Casual Dress"
}

func (d *DressFactory) NewDress(s string) Dress {
	if _, ok := d.dresses[s]; !ok {
		return nil
	}
	return d.dresses[s]
}

func (d *DressFactory) AddDress(s string, dress Dress) {
	d.dresses[s] = dress
}
