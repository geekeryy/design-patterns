package creational

import (
	"fmt"
	"sync"
)

func Singleton() {
	singleton := GetSingle()
	fmt.Println(singleton)
}

type Single struct{}

func (*Single) String() string {
	return "singleton"
}

var instance *Single

var _once sync.Once

func GetSingle() *Single {
	_once.Do(func() {
		instance = &Single{}
	})
	return instance
}
