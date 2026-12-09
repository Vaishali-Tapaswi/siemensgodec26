package main

import "fmt"

type Emp struct {
	Empno  int     `json:"empno"`
	Ename  string  `json:"empname"`
	Salary float32 `json:"sal"`
}

func (emp Emp) String() string {
	s := fmt.Sprintf("EmpNo - %d, EName - %s, Salary - %.2f  ", emp.Empno, emp.Ename, emp.Salary)
	return s
}
