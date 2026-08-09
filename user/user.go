package user

import (
	"errors"
	"strconv"
)

type Address struct {
	Country   string
	City      string
	Street    string
	House     int
	Apartment int
	Pcode     int
}

type Date struct {
	year  int
	month int
	day   int
}

func (this *Date) SetDate(y, m, d int) error {
	if y < 1900 || y > 2030 {
		return errors.New("Invalid year " + strconv.Itoa(y))
	}
	if m < 1 || m > 12 {
		return errors.New("Invalid month " + strconv.Itoa(m))
	}
	if d < 1 || d > 31 {
		return errors.New("Invalid day " + strconv.Itoa(d))
	}
	this.year = y
	this.month = m
	this.day = d
	return nil
}

func (this *Date) GetDate() (int, int, int) {
	return this.year, this.month, this.day
}

type User struct {
	Name string
	Age  float64
	Prof string
	Address
	Date
}

type Employee struct {
	Salary   float64
	Company  string
	Level    int
	Position string
	User
}

// petrAddr := user.Address{Country: "Pussia", City: "Piter", Pcode: 33455, Street: "Lenina", Apartment: 22, House: 4}
// petr := user.User{Name: "Petr", Age: 33, Address: petrAddr}
// err := petr.SetDate(1979, 5, 30)
