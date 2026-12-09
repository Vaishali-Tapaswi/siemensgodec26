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
/*	for i:=10;i<15;i++{
		emp := Emp{i, "aa", float32(i*100)}
		r, err := insert(db, emp)
		fmt.Println(i, "  rows affected = " , r, " err = ", err)
	}
	*/
	empslice, err :=Read(db)
	if err != nil {
        fmt.Println("Error in Read", err)
		return
    }
	for _, v := range empslice {
		fmt.Println(v)
	}

}