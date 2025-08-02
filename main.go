package main

import (
	"github.com/dgraph-io/badger/v4"
	"github.com/kataras/iris/v12"
	"log"
)

var db *badger.DB

func main() {
	app := iris.New()
	var err error
	db, err = badger.Open(badger.DefaultOptions("/tmp/badger"))
	if err != nil {
		log.Fatal(err)
	}
	err = app.Listen(`:8080`)
	if err != nil {
		panic("Error starting server")
	}
}
