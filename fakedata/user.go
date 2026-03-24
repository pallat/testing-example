package fakedata

import "fmt"

type User struct {
	ID        int    `fake:"{number:1,100}"`
	FirstName string `fake:"{firstname}"`
	LastName  string `fake:"{lastname}"`
	Email     string `fake:"{email}"`
	Phone     string `fake:"{phone}"`
	Country   string `fake:"{country}"`
}

func (u User) Info() string {
	return fmt.Sprintf("[%d] %s %s (%s) from %s", u.ID, u.FirstName, u.LastName, u.Email, u.Country)
}
