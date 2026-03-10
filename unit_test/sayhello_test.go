package main

import (
	"testing"

	golangmodules "github.com/rrrelll/golangmodules/v2"
)

func TestSayHello(t *testing.T) {

	result := golangmodules.SayHello("Akbar", 20)

	if result == "" {
		t.Error("Result kosong")
	}

}
