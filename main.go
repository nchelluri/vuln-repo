package main

import (
	"fmt"

	_ "github.com/aws/aws-sdk-go-v2"
	_ "github.com/aws/aws-sdk-go-v2/service/s3"
	_ "github.com/aws/aws-sdk-go-v2/service/sqs"
)

func main() {
	fmt.Println("Hi there")
}
