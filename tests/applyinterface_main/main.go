package main

import "github.com/ormy-go/gen"

type MainMethod interface {
	// FindLocal
	//
	// select * from @@table where id=@id
	FindLocal(id int) gen.T
}

func main() {}
