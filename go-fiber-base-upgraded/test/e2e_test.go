package test

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// in other file not showing
type Drink struct {
	Type string
	Cost string
}

func (d *Drink) getDrink(money int) Drink {
	return Drink{
		Type: "Cola",
		Cost: strconv.Itoa(money),
	}
}

// in my file showing
type IVendingMachine interface {
	GetDrink(money int) Drink
}

type App struct {
	vm IVendingMachine
}

func (this App) Run() {
	mydrink := this.vm.GetDrink(200)

	fmt.Println(json.Marshal(mydrink))
}
