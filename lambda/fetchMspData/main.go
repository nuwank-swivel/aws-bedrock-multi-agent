package main

import (
	"context"
	"encoding/json"
	"io/ioutil"
	"net/http"

	"github.com/aws/aws-lambda-go/lambda"
)

type AgentEvent struct {
	FunctionName string `json:"functionName"`
}

type Franchise struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func handler(ctx context.Context, event AgentEvent) ([]Franchise, error) {
	if event.FunctionName == "getFranchises" {
		resp, err := http.Get("https://mock-api.net/api/franchisedemo/franchise")
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}

		var franchises []Franchise
		err = json.Unmarshal(body, &franchises)
		if err != nil {
			return nil, err
		}
		return franchises, nil
	}
	return nil, nil
}

func main() {
	lambda.Start(handler)
}