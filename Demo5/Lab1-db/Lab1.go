package main

import (
	"fmt"
	"database/sql"
	_ "github.com/lib/pq"
)

func main(){
	connstr :=loadProps()
	fmt.Println("Connection str" , connstr)
    db, err := sql.Open("postgres", connstr)
    if err != nil {
        fmt.Println("Error in sql.Open", err)
		return
    }
    defer db.Close()
/*
	for i:=10;i<15;i++{
		emp := Emp{i, "aa", float32(i*100)}
		r, err := insert(db, emp)
		fmt.Println(i, "  rows affected = " , r, " err = ", err)
	}
*/	
	emp := Emp{11, "Eleven", 1100.11}
	update(db, emp)
	delete(db, 10)
	empslice, err :=read(db)
	if err != nil {
        fmt.Println("Error in Read", err)
		return
    }
	for _, v := range empslice {
		fmt.Println(v)
	}

}