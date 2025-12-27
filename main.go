package main

import (
	"graphql-demo/graphql"
	"log"
	"net/http"

	"github.com/graphql-go/handler"
)

func main() {
	handle := handler.New(&handler.Config{
		Schema: &graphql.Schema,
		Pretty: true,
	})

	http.Handle("/graphql", handle)

	log.Println("Server Running at http://localhost:8080/graphql")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
