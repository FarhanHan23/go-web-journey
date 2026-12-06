package main

import (
	"encoding/json"
	"fmt"
	"testing"
)

// decode =  unmarshal mengubah json menjadi tipe map atau object
func TestDecodeJSON(t *testing.T) {
	jsonString := `{"FirstName":"Mario","MiddleName":"Al","LastName":"Goetze","Age":30,"Retired":true}`
	jsonBytes := []byte(jsonString)

	player2 := &Player{}

	err := json.Unmarshal(jsonBytes, player2)
	if err != nil {
		panic(err)
	}

	fmt.Println(player2)
	fmt.Println(player2.FirstName)
	fmt.Println(player2.MiddleName)
	fmt.Println(player2.LastName)
}
