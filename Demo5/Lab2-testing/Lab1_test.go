package main 

import (
	"testing"
)
func TestHello(t *testing.T) {
	got := hello("abc")
	want := "Hello, abc"
    if got != want {
        t.Errorf("hello('abc') = %s; want %s", got, want)
    }
}
func TestAdd(t *testing.T){
	got := add(10,30)
	want := 40
    if got != want {
        t.Errorf("add(10,30) = %d; want %d", got, want)
    }
}