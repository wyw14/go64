package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go64/grant"
	"example.com/go64/authorizer"
)

func main() {
	v := grant.AccessGrant{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := authorizer.Process(context.Background(), []grant.AccessGrant{v}, func(got grant.AccessGrant) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
