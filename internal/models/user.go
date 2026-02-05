package models

import "encoding/gob"

type User struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"-"` // never sent
	Role     string `json:"role"`
}

var Users = []User{
	{ID: "1", Name: "Admin", Email: "admin@nuboxi.com", Password: "admin123", Role: "admin"},
	{ID: "2", Name: "User", Email: "user@nuboxi.com", Password: "user123", Role: "user"},
}

func init() { gob.Register(User{}) }
