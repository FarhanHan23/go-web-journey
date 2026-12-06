package main

import (
	"encoding/json"
	"fmt"
	"testing"
)

type User struct {
	FullName string `json:"Name"`
	Age      int
}

type Player struct {
	FirstName  string
	MiddleName string
	LastName   string
	Age        int
	retired    bool
}

func TestEncode(t *testing.T) {
	var object = []User{{FullName: "john wick", Age: 27}, {FullName: "ethan hunt", Age: 32}}
	var jsonData, err = json.Marshal(object)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	var jsonString = string(jsonData)
	fmt.Println(jsonString)

}

func TestJSONObject(t *testing.T) {
	customer := Player{
		FirstName:  "Cristiano",
		MiddleName: "Ronaldo",
		LastName:   "Senior",
		Age:        39,
		retired:    true,
	}

	bytes, _ := json.Marshal(customer)
	fmt.Println(string(bytes))
}
