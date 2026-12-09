package main 

import (
	
	"github.com/magiconair/properties"
)
type DbProp struct{
	host string
	port string 
	dbname string
	username string
	password string
}
var db DbProp
func loadProps() string{
	p := properties.MustLoadFile("dbconfig.properties", properties.UTF8)
	db.host = p.MustGetString("dbhost")
	db.port = p.GetString("port", "8080")
	db.dbname = p.MustGetString("dbname")
	db.username = p.MustGetString("username")
	db.password = p.MustGetString("password")
	return "postgres://"+db.username + ":" + db.password + "@"+ db.host +":"+ db.port + "/"+ db.dbname + "?sslmode=prefer"	
}
