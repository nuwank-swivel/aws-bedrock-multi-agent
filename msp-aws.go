package main

import (
	"os"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsbedrock"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsevents"
	"github.com/aws/aws-cdk-go/awscdk/v2/awseventstargets"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awslambda"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/aws/jsii-runtime-go"
)

type MspAwsStackProps struct {
	awscdk.StackProps
}

const (
	getFranchisesFn = "getFranchises"
	getOrdersFn     = "getOrders"
	updateEmailFn   = "updateEmail"
	createDraftFn   = "createDraft"
)

func NewMspAwsStack(scope constructs.Construct, id string, props *MspAwsStackProps) awscdk.Stack {
	var sprops awscdk.StackProps
	if props != nil {
		sprops = props.StackProps
	}
	stack := awscdk.NewStack(scope, &id, &sprops)

	// The code that defines your stack goes here

	foundationModel := *awsbedrock.FoundationModelIdentifier_AMAZON_NOVA_LITE_V1_0().ModelId()
	// IAM Role for Lambda Functions
	lambdaRole := awsiam.NewRole(stack, jsii.String("LambdaRole"), &awsiam.RoleProps{
		AssumedBy: awsiam.NewServicePrincipal(jsii.String("lambda.amazonaws.com"), nil),
		ManagedPolicies: &[]awsiam.IManagedPolicy{
			awsiam.ManagedPolicy_FromAwsManagedPolicyName(jsii.String("service-role/AWSLambdaBasicExecutionRole")),
		},
	})

	// IAM Role for Bedrock Agents
	bedrockRole := awsiam.NewRole(stack, jsii.String("BedrockRole"), &awsiam.RoleProps{
		AssumedBy: awsiam.NewServicePrincipal(jsii.String("bedrock.amazonaws.com"), nil),
	})

	bedrockRole.AddToPolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Actions:   jsii.Strings("sts:AssumeRole"),
		Resources: jsii.Strings("*"),
	}))

	bedrockRole.AddToPolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Actions: jsii.Strings(
			"bedrock:CreateAgent",
			"bedrock:UpdateAgent",
			"bedrock:DeleteAgent",
			"bedrock:GetAgent",
			"bedrock:ListAgents",
			"bedrock:PrepareAgent",

			"bedrock:CreateAgentAlias",
			"bedrock:UpdateAgentAlias",
			"bedrock:DeleteAgentAlias",
			"bedrock:GetAgentAlias",
			"bedrock:ListAgentAliases",

			"bedrock:AssociateAgentCollaborator",
			"bedrock:DisassociateAgentCollaborator",
			"bedrock:ListAgentCollaborators",

			"bedrock:InvokeModel",
			"bedrock:InvokeModelWithResponseStream",
			"bedrock:InvokeAgent",
		),
		Resources: jsii.Strings("*"),
	}))

	bedrockRole.AddToPolicy(awsiam.NewPolicyStatement(&awsiam.PolicyStatementProps{
		Actions:   jsii.Strings("lambda:InvokeFunction"),
		Resources: jsii.Strings("*"),
	}))

	// Lambda Functions
	fetchMspDataLambda := awslambda.NewFunction(stack, jsii.String("FetchMspDataLambda"), &awslambda.FunctionProps{
		Runtime: awslambda.Runtime_PROVIDED_AL2023(),
		Handler: jsii.String("main"),
		Code:    awslambda.Code_FromAsset(jsii.String("lambda/fetchMspData"), nil),
		Role:    lambdaRole,
	})

	updateEmailLambda := awslambda.NewFunction(stack, jsii.String("UpdateEmailLambda"), &awslambda.FunctionProps{
		Runtime: awslambda.Runtime_PROVIDED_AL2023(),
		Handler: jsii.String("main"),
		Code:    awslambda.Code_FromAsset(jsii.String("lambda/updateEmail"), nil),
		Role:    lambdaRole,
	})

	createDraftLambda := awslambda.NewFunction(stack, jsii.String("CreateDraftLambda"), &awslambda.FunctionProps{
		Runtime: awslambda.Runtime_PROVIDED_AL2023(),
		Handler: jsii.String("main"),
		Code:    awslambda.Code_FromAsset(jsii.String("lambda/createDraft"), nil),
		Role:    lambdaRole,
	})

	fetchEmailsLambda := awslambda.NewFunction(stack, jsii.String("FetchEmailsLambda"), &awslambda.FunctionProps{
		Runtime: awslambda.Runtime_PROVIDED_AL2023(),
		Handler: jsii.String("main"),
		Code:    awslambda.Code_FromAsset(jsii.String("lambda/fetchEmails"), nil),
		Role:    lambdaRole,
	})

	// EventBridge Rule
	rule := awsevents.NewRule(stack, jsii.String("FetchEmailsSchedule"), &awsevents.RuleProps{
		Schedule: awsevents.Schedule_Cron(&awsevents.CronOptions{
			Minute: jsii.String("0"),
			Hour:   jsii.String("0"),
		}),
	})

	rule.AddTarget(awseventstargets.NewLambdaFunction(fetchEmailsLambda, nil))

	// Common Action Groups
	fetchMspDataActionGroup := &awsbedrock.CfnAgent_AgentActionGroupProperty{
		ActionGroupName: jsii.String("FetchMspData"),
		FunctionSchema: &awsbedrock.CfnAgent_FunctionSchemaProperty{
			Functions: []interface{}{
				&awsbedrock.CfnAgent_FunctionProperty{
					Name:        jsii.String(getFranchisesFn),
					Description: jsii.String("Fetch MSP data"),
				},
				&awsbedrock.CfnAgent_FunctionProperty{
					Name:        jsii.String(getOrdersFn),
					Description: jsii.String("Fetch MSP data"),
				},
			},
		},
		ActionGroupExecutor: &awsbedrock.CfnAgent_ActionGroupExecutorProperty{
			Lambda: fetchMspDataLambda.FunctionArn(),
		},
	}

	updateEmailActionGroup := &awsbedrock.CfnAgent_AgentActionGroupProperty{
		ActionGroupName: jsii.String("UpdateEmail"),
		FunctionSchema: &awsbedrock.CfnAgent_FunctionSchemaProperty{
			Functions: []interface{}{
				&awsbedrock.CfnAgent_FunctionProperty{
					Name:        jsii.String(updateEmailFn),
					Description: jsii.String("Update email category and read status"),
					Parameters: map[string]interface{}{
						"category_name": &awsbedrock.CfnAgent_ParameterDetailProperty{
							Type:     jsii.String("string"),
							Required: jsii.Bool(true),
						},
						"is_read": &awsbedrock.CfnAgent_ParameterDetailProperty{
							Type:     jsii.String("boolean"),
							Required: jsii.Bool(true),
						},
						"email_id": &awsbedrock.CfnAgent_ParameterDetailProperty{
							Type:     jsii.String("string"),
							Required: jsii.Bool(true),
						},
					},
				},
			},
		},
		ActionGroupExecutor: &awsbedrock.CfnAgent_ActionGroupExecutorProperty{
			Lambda: updateEmailLambda.FunctionArn(),
		},
	}

	createDraftActionGroup := &awsbedrock.CfnAgent_AgentActionGroupProperty{
		ActionGroupName: jsii.String("CreateDraft"),
		FunctionSchema: &awsbedrock.CfnAgent_FunctionSchemaProperty{
			Functions: []interface{}{
				&awsbedrock.CfnAgent_FunctionProperty{
					Name:        jsii.String(createDraftFn),
					Description: jsii.String("Create a draft email reply"),
					Parameters: map[string]interface{}{
						"to": &awsbedrock.CfnAgent_ParameterDetailProperty{
							Type:     jsii.String("string"),
							Required: jsii.Bool(true),
						},
						"from": &awsbedrock.CfnAgent_ParameterDetailProperty{
							Type:     jsii.String("string"),
							Required: jsii.Bool(true),
						},
						"message_id": &awsbedrock.CfnAgent_ParameterDetailProperty{
							Type:     jsii.String("string"),
							Required: jsii.Bool(true),
						},
						"message_content": &awsbedrock.CfnAgent_ParameterDetailProperty{
							Type:     jsii.String("string"),
							Required: jsii.Bool(true),
						},
					},
				},
			},
		},
		ActionGroupExecutor: &awsbedrock.CfnAgent_ActionGroupExecutorProperty{
			Lambda: createDraftLambda.FunctionArn(),
		},
	}

	// Bedrock Agents

	emailClassifierAgent := awsbedrock.NewCfnAgent(stack, jsii.String("EmailClassifierAgent"), &awsbedrock.CfnAgentProps{
		AgentName:            jsii.String("email-classifier-agent"),
		FoundationModel:      jsii.String(foundationModel),
		Instruction:          readInstruction("./agent_instructions/email_classifier_agent_instruction.md"),
		AgentResourceRoleArn: bedrockRole.RoleArn(),
		AutoPrepare:          jsii.Bool(true),
	})

	awscdk.NewCfnOutput(stack, jsii.String("EmailClassifierAgentId"), &awscdk.CfnOutputProps{
		Value: emailClassifierAgent.AttrAgentId(),
	})

	emailClassifierAgentAlias := awsbedrock.NewCfnAgentAlias(stack, jsii.String("EmailClassifierAgentAlias"), &awsbedrock.CfnAgentAliasProps{
		AgentAliasName: jsii.String("email-classifier-agent-alias"),
		AgentId:        emailClassifierAgent.AttrAgentId(),
	})
	emailClassifierAgentAlias.AddDependency(emailClassifierAgent)

	lateOrderHandlingAgent := awsbedrock.NewCfnAgent(stack, jsii.String("LateOrderHandlingAgent"), &awsbedrock.CfnAgentProps{
		AgentName:            jsii.String("late-order-handling-agent"),
		FoundationModel:      jsii.String(foundationModel),
		Instruction:          readInstruction("./agent_instructions/late_order_handling_agent_instruction.md"),
		AgentResourceRoleArn: bedrockRole.RoleArn(),
		ActionGroups: []interface{}{
			fetchMspDataActionGroup,
			updateEmailActionGroup,
			createDraftActionGroup,
		},
		AutoPrepare: jsii.Bool(true),
	})

	awscdk.NewCfnOutput(stack, jsii.String("LateOrderHandlingAgentId"), &awscdk.CfnOutputProps{
		Value: lateOrderHandlingAgent.AttrAgentId(),
	})

	lateOrderHandlingAgentAlias := awsbedrock.NewCfnAgentAlias(stack, jsii.String("LateOrderHandlingAgentAlias"), &awsbedrock.CfnAgentAliasProps{
		AgentAliasName: jsii.String("late-order-handling-agent-alias"),
		AgentId:        lateOrderHandlingAgent.AttrAgentId(),
	})
	lateOrderHandlingAgentAlias.AddDependency(lateOrderHandlingAgent)

	orderStatusHandlingAgent := awsbedrock.NewCfnAgent(stack, jsii.String("OrderStatusHandlingAgent"), &awsbedrock.CfnAgentProps{
		AgentName:            jsii.String("order-status-handling-agent"),
		FoundationModel:      jsii.String(foundationModel),
		Instruction:          readInstruction("./agent_instructions/order_status_handling_agent_instruction.md"),
		AgentResourceRoleArn: bedrockRole.RoleArn(),
		ActionGroups: []interface{}{
			fetchMspDataActionGroup,
			updateEmailActionGroup,
			createDraftActionGroup,
		},
		AutoPrepare: jsii.Bool(true),
	})

	awscdk.NewCfnOutput(stack, jsii.String("OrderStatusHandlingAgentId"), &awscdk.CfnOutputProps{
		Value: orderStatusHandlingAgent.AttrAgentId(),
	})

	orderStatusHandlingAgentAlias := awsbedrock.NewCfnAgentAlias(stack, jsii.String("orderStatusHandlingAgentAlias"), &awsbedrock.CfnAgentAliasProps{
		AgentAliasName: jsii.String("order-status-handling-agent-alias"),
		AgentId:        orderStatusHandlingAgent.AttrAgentId(),
	})
	orderStatusHandlingAgentAlias.AddDependency(orderStatusHandlingAgent)

	supervisorAgent := awsbedrock.NewCfnAgent(stack, jsii.String("SupervisorAgent"), &awsbedrock.CfnAgentProps{
		AgentName:            jsii.String("supervisor-agent"),
		FoundationModel:      jsii.String(foundationModel),
		Instruction:          readInstruction("./agent_instructions/supervisor_agent_instruction.md"),
		AgentResourceRoleArn: bedrockRole.RoleArn(),
		AgentCollaboration:   jsii.String("SUPERVISOR"),
		AgentCollaborators: []interface{}{
			&awsbedrock.CfnAgent_AgentCollaboratorProperty{
				AgentDescriptor: &awsbedrock.CfnAgent_AgentDescriptorProperty{
					AliasArn: emailClassifierAgentAlias.AttrAgentAliasArn(),
				},
				CollaborationInstruction: jsii.String("Use this agent to classify incoming emails"),
				CollaboratorName:         jsii.String("email-classifier-agent"),
			},
			&awsbedrock.CfnAgent_AgentCollaboratorProperty{
				AgentDescriptor: &awsbedrock.CfnAgent_AgentDescriptorProperty{
					AliasArn: lateOrderHandlingAgentAlias.AttrAgentAliasArn(),
				},
				CollaborationInstruction: jsii.String("Use this agent to to handle late order related emails"),
				CollaboratorName:         jsii.String("late-order-handling-agent"),
			},
			&awsbedrock.CfnAgent_AgentCollaboratorProperty{
				AgentDescriptor: &awsbedrock.CfnAgent_AgentDescriptorProperty{
					AliasArn: orderStatusHandlingAgentAlias.AttrAgentAliasArn(),
				},
				CollaborationInstruction: jsii.String("Use this agent to to handle order status related emails"),
				CollaboratorName:         jsii.String("order-status-handling-agent"),
			},
		},
		AutoPrepare: jsii.Bool(true),
	})

	supervisorAgent.AddDependency(emailClassifierAgentAlias)
	supervisorAgent.AddDependency(lateOrderHandlingAgentAlias)
	supervisorAgent.AddDependency(orderStatusHandlingAgentAlias)

	// Output Supervisor Agent ID
	awscdk.NewCfnOutput(stack, jsii.String("SupervisorAgentId"), &awscdk.CfnOutputProps{
		Value: supervisorAgent.AttrAgentId(),
	})

	// Grant bedrock invoke permissions
	fetchMspDataLambda.AddPermission(jsii.String("BedrockPermission"), &awslambda.Permission{
		Principal: awsiam.NewServicePrincipal(jsii.String("bedrock.amazonaws.com"), nil),
		Action:    jsii.String("lambda:InvokeFunction"),
		SourceArn: lateOrderHandlingAgent.AttrAgentArn(),
	})

	fetchMspDataLambda.AddPermission(jsii.String("BedrockPermission2"), &awslambda.Permission{
		Principal: awsiam.NewServicePrincipal(jsii.String("bedrock.amazonaws.com"), nil),
		Action:    jsii.String("lambda:InvokeFunction"),
		SourceArn: orderStatusHandlingAgent.AttrAgentArn(),
	})

	updateEmailLambda.AddPermission(jsii.String("BedrockPermission"), &awslambda.Permission{
		Principal: awsiam.NewServicePrincipal(jsii.String("bedrock.amazonaws.com"), nil),
		Action:    jsii.String("lambda:InvokeFunction"),
		SourceArn: lateOrderHandlingAgent.AttrAgentArn(),
	})

	updateEmailLambda.AddPermission(jsii.String("BedrockPermission2"), &awslambda.Permission{
		Principal: awsiam.NewServicePrincipal(jsii.String("bedrock.amazonaws.com"), nil),
		Action:    jsii.String("lambda:InvokeFunction"),
		SourceArn: orderStatusHandlingAgent.AttrAgentArn(),
	})

	createDraftLambda.AddPermission(jsii.String("BedrockPermission"), &awslambda.Permission{
		Principal: awsiam.NewServicePrincipal(jsii.String("bedrock.amazonaws.com"), nil),
		Action:    jsii.String("lambda:InvokeFunction"),
		SourceArn: lateOrderHandlingAgent.AttrAgentArn(),
	})

	createDraftLambda.AddPermission(jsii.String("BedrockPermission2"), &awslambda.Permission{
		Principal: awsiam.NewServicePrincipal(jsii.String("bedrock.amazonaws.com"), nil),
		Action:    jsii.String("lambda:InvokeFunction"),
		SourceArn: orderStatusHandlingAgent.AttrAgentArn(),
	})

	return stack
}

func main() {
	defer jsii.Close()

	app := awscdk.NewApp(nil)

	NewMspAwsStack(app, "MspAwsStack", &MspAwsStackProps{
		awscdk.StackProps{
			Env: env(),
		},
	})

	app.Synth(nil)
}

// env determines the AWS environment (account+region) in which our stack is to
// be deployed. For more information see: https://docs.aws.amazon.com/cdk/latest/guide/environments.html
func env() *awscdk.Environment {
	// If unspecified, this stack will be "environment-agnostic".
	// Account/Region-dependent features and context lookups will not work, but a
	// single synthesized template can be deployed anywhere.
	//---------------------------------------------------------------------------
	// return nil

	// Uncomment if you know exactly what account and region you want to deploy
	// the stack to. This is the recommendation for production stacks.
	//---------------------------------------------------------------------------
	return &awscdk.Environment{
		Account: jsii.String("845719591791"),
		Region:  jsii.String("us-east-1"),
	}

	// Uncomment to specialize this stack for the AWS Account and Region that are
	// implied by the current CLI configuration. This is recommended for dev
	// stacks.
	//---------------------------------------------------------------------------
	// return &awscdk.Environment{
	//  Account: jsii.String(os.Getenv("CDK_DEFAULT_ACCOUNT")),
	//  Region:  jsii.String(os.Getenv("CDK_DEFAULT_REGION")),
	// }
}

func readInstruction(fileName string) *string {
	content, err := os.ReadFile(fileName)
	if err != nil {
		panic(err)
	}
	return jsii.String(string(content))
}
