package main 

import (
	"database/sql"
)


func Read(db *sql.DB) ([]Emp, error) {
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
/* 
func update(emp Emp) (rowsaffected int64, err error) {
    sql := "update empdata set ename=$1, salary=$2 where empno=$3 "
    result, err := db.Exec(sql, args...)
    if err != nil {
        return 0, err
    }
	return db.RowsAffected()

}
 
func delete(empno int) (bool, error) {
    sql := "delete from empdata where empno=$1 returning 1"
    rowsaffected, err := queryAffected(sql, empno)
    if err != nil {
        return false, err
    }
    return rowsaffected > 0, nil
}
*/