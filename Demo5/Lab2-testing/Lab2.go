package main

import (
	"errors"
	"strconv"
)
func divide(str1, str2 string) (int, error){
	n1, err := strconv.Atoi(str1)
	n2, err1 := strconv.Atoi(str2)
	if err != nil || err1 != nil {
		return 0, err
	}
	if n2 == 0 {
		return 0, errors.New("require second args nonzero")
	}
	return n1/n2, nil
}
/*
func main(){
	ans, err := divide("10", "5")
	fmt.Println("Divide of 10 and 5 is returning " , ans, err)
	ans, err = divide("a10", "5")
	fmt.Println("Divide of a10 and 5 is returning " , ans, err)
	ans, err = divide("10", "a5")
	fmt.Println("Divide of a10 and 5 is returning " , ans, err)
	ans, err = divide("10", "0")
	fmt.Println("Divide of a10 and 5 is returning " , ans, err)
}
*/