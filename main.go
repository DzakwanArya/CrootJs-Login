package main

import (
	"context"
	"fmt"
	"google.golang.org/api/idtoken"
)

func main() {
	ctx := context.Background()

	fmt.Println("Testing idtoken...")

	
	_, err := idtoken.Validate(ctx, "601919845241-hbvbbdd0akevvsq1rf3bi1s3gv9253du.apps.googleusercontent.com", "")
	if err != nil {
		fmt.Println("Token invalid (expected):", err)
	}
}