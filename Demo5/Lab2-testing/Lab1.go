package main 

import "fmt"

func hello(str string) string{
	return "Hello, " +  str
}
func add(n1 int, n2 int) int {
	return n1+n2
}
func main(){
	fmt.Println(hello("Vaishali"))
	fmt.Println("Add of 10 and 20 is " , add(10,20))
}