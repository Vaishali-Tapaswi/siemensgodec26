package main 

import (
	"database/sql"
	"fmt"
)


func read(db *sql.DB) ([]Emp, error) {
    sql := "select empno, ename, salary from emptable"
    rows, err := db.Query(sql)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
 
    var emps []Emp
    for rows.Next() {
        var emp Emp
        err := rows.Scan(&emp.Empno, &emp.Ename, &emp.Salary)
        if err != nil {
            return nil, err
        }
        emps = append(emps, emp)
    }
    return emps, nil
}


func insert(db *sql.DB,emp Emp) ( rowsaffected int64, err error) {
    sql := "insert into emptable values ($1,$2,$3)"
    result, err := db.Exec(sql, emp.Empno, emp.Ename, emp.Salary)
    if err != nil {
        return 0, err
    }
	return result.RowsAffected()
}

func update(db *sql.DB, emp Emp) ( rowsaffected int64, err error) {
    sql := "update  emptable set ename=$1, salary=$2 where empno = $3"
    result, err := db.Exec(sql, emp.Ename, emp.Salary, emp.Empno )
    if err != nil {
        return 0, err
    }
	return result.RowsAffected()
}


 
func delete(db *sql.DB, empno int) bool {
    sql := "delete from emptable where empno = $1"
    result, err := db.Exec(sql, empno)
    if err != nil {
        fmt.Println("err delete ", err)
    }
	rowsaffected , _ := result.RowsAffected()
    return rowsaffected ==1
}
