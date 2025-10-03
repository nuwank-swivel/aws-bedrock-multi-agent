# Project Overview

This is an AWS Cloud Development Kit (CDK) project for defining infrastructure as code, written in the Go programming language. The project is currently a blank slate, intended to be used as a starting point for defining AWS resources. The main application file is `msp-aws.go`, which sets up a basic CDK stack.

## Building and Running

The following commands are used to work with this project:

*   **`go mod download`**: Downloads the necessary Go module dependencies.
*   **`go test`**: Runs the unit tests for the project.
*   **`cdk synth`**: Emits the synthesized CloudFormation template.
*   **`cdk deploy`**: Deploys the stack to your default AWS account/region.
*   **`cdk diff`**: Compares the deployed stack with the current state.

The `cdk.json` file specifies that the CDK app is executed by running `go mod download && go run msp-aws.go`.

## Development Conventions

The code in `msp-aws.go` follows the standard structure for a Go CDK application. The `env()` function in this file is used to configure the AWS environment (account and region) for deployment. For production stacks, it is recommended to explicitly specify the account and region. For development stacks, the environment can be determined from the current AWS CLI configuration.
