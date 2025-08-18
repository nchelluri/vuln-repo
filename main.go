package main

import (
	"crypto/sha3"
	"fmt"

	_ "github.com/aws/aws-sdk-go-v2"
	_ "github.com/aws/aws-sdk-go-v2/service/s3"
	_ "github.com/aws/aws-sdk-go-v2/service/sqs"
)

func main() {
	fmt.Println("Hi there")

	fmt.Println(sha3.Sum224([]byte{1, 2, 3, 4}))
}
