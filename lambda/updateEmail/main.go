package main

import (
	"context"
	"log"
	"os"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/microsoftgraph/msgraph-sdk-go"
	"github.com/microsoftgraph/msgraph-sdk-go/models"
)

type AgentEvent struct {
	FunctionName    string                 `json:"functionName"`
	FunctionRequest map[string]interface{} `json:"functionRequest"`
}

func handler(ctx context.Context, event AgentEvent) (string, error) {
	if event.FunctionName == "updateEmail" {
		tenantId := os.Getenv("GRAPH_API_TENANT_ID")
		clientId := os.Getenv("GRAPH_API_CLIENT_ID")
		clientSecret := os.Getenv("GRAPH_API_CLIENT_SECRET")
		userPrincipalName := os.Getenv("USER_PRINCIPAL_NAME")

		cred, err := azidentity.NewClientSecretCredential(tenantId, clientId, clientSecret, nil)
		if err != nil {
			log.Fatalf("failed to create credential: %v", err)
		}

		client, err := msgraphsdk.NewGraphServiceClientWithCredentials(cred, nil)
		if err != nil {
			log.Fatalf("failed to create graph service client: %v", err)
		}

		emailId := event.FunctionRequest["email_id"].(string)
		categoryName := event.FunctionRequest["category_name"].(string)
		isRead := event.FunctionRequest["isRead"].(bool)

		message := models.NewMessage()
		message.SetIsRead(&isRead)
		categories := []string{categoryName}
		message.SetCategories(categories)

		_, err = client.Users().ByUserId(userPrincipalName).Messages().ByMessageId(emailId).Patch(ctx, message, nil)
		if err != nil {
			return "", err
		}

		return "Email updated successfully", nil
	}
	return "Invalid function name", nil
}

func main() {
	lambda.Start(handler)
}