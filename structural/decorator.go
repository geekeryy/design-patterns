package structural

import "fmt"

func Decorator() {
	pizza := &Pizza{Cost: 10}

	fmt.Println(pizza.GetCost())

	pizzaWithTomato := &TomatoTopping{IPizza: pizza}
	fmt.Println(pizzaWithTomato.GetCost())

	pizzaWithCheeseAndTomato := &CheeseTopping{IPizza: pizzaWithTomato}
	fmt.Println(pizzaWithCheeseAndTomato.GetCost())
}

type IPizza interface {
	GetCost() int
}

type Pizza struct {
	Cost int
}

func (p *Pizza) GetCost() int {
	return p.Cost
}

type TomatoTopping struct {
	IPizza
}

func (t *TomatoTopping) GetCost() int {
	return t.IPizza.GetCost() + 3
}

type CheeseTopping struct {
	IPizza
}

func (c *CheeseTopping) GetCost() int {
	return c.IPizza.GetCost() + 5
}
