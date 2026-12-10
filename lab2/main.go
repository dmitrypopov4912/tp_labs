package main

import "fmt"

type GameObject struct {
	id   int
	name string
	x, y int
}

func (o *GameObject) getID() int {
	return o.id
}

func (o *GameObject) getName() string {
	return o.name
}

func (o *GameObject) getX() int {
	return o.x
}

func (o *GameObject) getY() int {
	return o.y
}

type Unit struct {
	GameObject
	hp float64
}

func NewUnit(id int, name string, x, y int, hp float64) *Unit {
	return &Unit{
		GameObject: GameObject{id: id, name: name, x: x, y: y},
		hp:         hp,
	}
}

func (u *Unit) isAlive() bool {
	return u.hp > 0
}

func (u *Unit) getHP() float64 {
	return u.hp
}

func (u *Unit) receiveDamage(damage float64) {
	if damage > 0 {
		newHp := u.hp - damage
		if newHp < 0 {
			u.hp = 0
			return
		}
		u.hp = newHp
	}
}

type Archer struct {
	Unit
	attackDamage float64
}

func NewArcher(id int, name string, x, y int, hp, damage float64) *Archer {
	return &Archer{
		Unit:         *NewUnit(id, name, x, y, hp),
		attackDamage: damage,
	}
}

func (a *Archer) Attack(unit *Unit) {
	if a.isAlive() && unit != nil {
		unit.receiveDamage(a.attackDamage)
	}
}

func (a *Archer) Move(x, y int) {
	if a.isAlive() {
		a.x += x
		a.y += y
	}
}

type Attacker interface {
	Attack(u *Unit)
}

type Moveable interface {
	Move(x, y int)
}

type Building struct {
	GameObject
	built bool
}

func NewBuilding(id int, name string, x, y int, built bool) *Building {
	return &Building{
		GameObject: GameObject{id: id, name: name, x: x, y: y},
		built:      built,
	}
}

func (b *Building) isBuilt() bool {
	return b.built
}

type Fort struct {
	Building
	attackDamage float64
}

func NewFort(id int, name string, x, y int, built bool, damage float64) *Fort {
	return &Fort{
		Building:     *NewBuilding(id, name, x, y, built),
		attackDamage: damage,
	}
}

func (f *Fort) Attack(unit *Unit) {
	if f.isBuilt() && unit != nil {
		unit.receiveDamage(f.attackDamage)
	}
}

type MobileHouse struct {
	Building
}

func NewMobileHouse(id int, name string, x, y int, built bool) *MobileHouse {
	return &MobileHouse{
		Building: *NewBuilding(id, name, x, y, built),
	}
}

func (mh *MobileHouse) Move(x, y int) {
	if mh.isBuilt() {
		mh.x += x
		mh.y += y
	}
}

func main() {
	archer := NewArcher(1, "Лучник 1", 0, 0, 40, 30)
	fort := NewFort(2, "Крепость 1", 5, 5, true, 50)
	house := NewMobileHouse(3, "Дом на Колесах 1", 1, 1, true)
	unit := NewUnit(4, "Вражеский Юнит 1", 5, 4, 120)

	slMove := []struct {
		object *GameObject
		m      Moveable
		dx, dy int
	}{
		{&archer.GameObject, archer, 2, 3},
		{&house.GameObject, house, 3, 1},
	}

	for _, move := range slMove {
		move.m.Move(move.dx, move.dy)
		fmt.Printf("%s (id=%d) переместился в (%d, %d)\n", move.object.getName(), move.object.getID(), move.object.getX(), move.object.getY())
	}

	slAtt := []struct {
		name     string
		attacker Attacker
	}{
		{archer.getName(), archer},
		{fort.getName(), fort},
	}

	for _, a := range slAtt {
		a.attacker.Attack(unit)
		fmt.Printf("%s атакует, у unit %.2f HP\n", a.name, unit.getHP())
	}

	fmt.Printf("unit жив: %t\n", unit.isAlive())
}
