package main

import "github.com/aws/aws-lambda-go/lambda"

func handler() (string, error) {
	return "Fetching MSP data!", nil
}

func main() {
	lambda.Start(handler)
}
