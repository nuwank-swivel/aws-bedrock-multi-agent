package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime"
	"github.com/microsoftgraph/msgraph-sdk-go"
	"github.com/microsoftgraph/msgraph-sdk-go/models"
)

type Email struct {
	ID      string `json:"id"`
	From    string `json:"from"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
	Thread  []Email `json:"thread,omitempty"`
}

func handler(ctx context.Context, event events.CloudWatchEvent) (string, error) {
	tenantId := os.Getenv("GRAPH_API_TENANT_ID")
	clientId := os.Getenv("GRAPH_API_CLIENT_ID")
	clientSecret := os.Getenv("GRAPH_API_CLIENT_SECRET")
	supervisorAgentId := os.Getenv("SUPERVISOR_AGENT_ID")
	supervisorAgentAliasId := os.Getenv("SUPERVISOR_AGENT_ALIAS_ID")
	userPrincipalName := os.Getenv("USER_PRINCIPAL_NAME")

	cred, err := azidentity.NewClientSecretCredential(tenantId, clientId, clientSecret, nil)
	if err != nil {
		log.Fatalf("failed to create credential: %v", err)
	}

	client, err := msgraphsdk.NewGraphServiceClientWithCredentials(cred, nil)
	if err != nil {
		log.Fatalf("failed to create graph service client: %v", err)
	}

	result, err := client.Users().ByUserId(userPrincipalName).Messages().Get(ctx, &users.ItemMessagesRequestBuilderGetQueryParameters{
		Filter: "isRead eq false",
	})
	if err != nil {
		log.Fatalf("failed to get messages: %v", err)
	}

	var emails []Email
	for _, message := range result.GetValue() {
		email := Email{
			ID:      *message.GetId(),
			From:    *message.GetFrom().GetEmailAddress().GetAddress(),
			Subject: *message.GetSubject(),
			Body:    *message.GetBody().GetContent(),
		}

		// Fetch the whole thread for each email
		threadResult, err := client.Users().ByUserId(userPrincipalName).Messages().ByMessageId(*message.GetId()).Get(ctx, nil)
		if err != nil {
			log.Printf("failed to get message thread for message %s: %v", *message.GetId(), err)
			// still append the single email
			emails = append(emails, email)
			continue
		}

		conversationId := threadResult.GetConversationId()
		if conversationId != nil {
			filter := fmt.Sprintf("conversationId eq '%s'", *conversationId)
			threadMessages, err := client.Users().ByUserId(userPrincipalName).Messages().Get(ctx, &users.ItemMessagesRequestBuilderGetQueryParameters{
				Filter: filter,
			})
			if err != nil {
				log.Printf("failed to get thread messages for conversation %s: %v", *conversationId, err)
			} else {
				for _, threadMessage := range threadMessages.GetValue() {
					email.Thread = append(email.Thread, Email{
						ID:      *threadMessage.GetId(),
						From:    *threadMessage.GetFrom().GetEmailAddress().GetAddress(),
						Subject: *threadMessage.GetSubject(),
						Body:    *threadMessage.GetBody().GetContent(),
					})
				}
			}
		}

		emails = append(emails, email)
	}

	if len(emails) > 0 {
		cfg, err := config.LoadDefaultConfig(ctx)
		if err != nil {
			log.Fatalf("unable to load SDK config, %v", err)
		}

		bedrockClient := bedrockagentruntime.NewFromConfig(cfg)

		emailBytes, err := json.Marshal(emails)
		if err != nil {
			log.Fatalf("failed to marshal emails: %v", err)
		}

		input := &bedrockagentruntime.InvokeAgentInput{
			AgentId:     &supervisorAgentId,
			AgentAliasId: &supervisorAgentAliasId,
			SessionId:   "mysession", // A unique session ID
			InputText:   string(emailBytes),
		}

		_, err = bedrockClient.InvokeAgent(ctx, input)
		if err != nil {
			log.Fatalf("failed to invoke agent: %v", err)
		}

		return "Successfully invoked agent with emails", nil
	}

	return "No unread emails found", nil
}

func main() {
	lambda.Start(handler)
}