package main

import (
	"fmt"
	"io"
	"net/http"
	"encoding/json"
)
func processPost(w http.ResponseWriter, req *http.Request) {
	defer req.Body.Close()
	barr, err := io.ReadAll(req.Body)
	fmt.Println(string(barr))
	var emp Emp
	err = json.Unmarshal(barr, &emp)
	if err != nil {
		fmt.Println("UnMarshaling Error ", err)
	}
	fmt.Println("Unmarshalled ", emp)
	// send some thing back ... 
	
}
func processGet(w http.ResponseWriter, req *http.Request) {

	emp1 := Emp{101, "Simple", 111.111}
	emp2 := Emp{201, "Complex", 222.222}
	empslice := []Emp{emp1, emp2}
	barr, err := json.Marshal(empslice)
	if err != nil {
		fmt.Println("Marshaling Error ", err)
	} else {
		w.Write(barr)
	}

}

func main() {
	baseHandler := func(w http.ResponseWriter, req *http.Request) {
		io.WriteString(w, "<h1>Index Page</h1>")
	}
	helloHandler := func(w http.ResponseWriter, req *http.Request) {
		switch req.Method {
		case http.MethodGet:
			processGet(w,req)
		case http.MethodPost:
			processPost(w, req)
		case http.MethodPut:
			io.WriteString(w, "<h1>PUT: Data updated</h1>")
		case http.MethodDelete:
			io.WriteString(w, "<h1>DELETE: Data deleted</h1>")
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}

	}
	http.HandleFunc("/", baseHandler)
	http.HandleFunc("/hello", helloHandler)
	fmt.Println("Starting server on 8080")
	http.ListenAndServe(":8080", nil)

}
