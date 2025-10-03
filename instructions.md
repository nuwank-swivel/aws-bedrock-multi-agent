## Overall architecture

This is a AWS CDK app. This app defines a multi-agentic workflow with AWS bedrock. It is supported by a set of lambda functions.

## Tasks

- TODO create lambda functions for business logic (these are invoked by AWS Bedrock agents. Use the proper input event types)
  - TODO fetch msp data lambda (just a GET request)
  - TODO update email lambda (sends an outlook email update call via microsoft graph API, can update category and read status)
  - TODO create draft lambda (create a draft email reply via microsoft graph API, receives to, from, message_id and message_content from the agent as parameters)
  - TODO fetch emails lambda (this is **not** invoked by Bedrock agents. This lambda fetch all unread email from an outlook mailbox via microsoft graph API and sends a request to trigger the bedrock supervisor agent)
- TODO create the Bedrock agents
  - TODO supervisor agent
  - TODO email classifier agent
  - TODO late order handling agent - should include an action group which connects to fetch msp data lambda, functions getFranchises - should include an action group which connects to update email lambda, functions updateEmail with category_name and is_read parameters. - should include an action group which connects to create draft lambda, functions createDraft with to, from, message_id, message_content parameters.
  - TODO order status handling agent - should include an action group which connects to fetch msp data lambda, functions getOrders - should include an action group which connects to update email lambda, functions updateEmail with category_name and is_read parameters. - should include an action group which connects to create draft lambda, functions createDraft with to, from, message_id, message_content
- TODO Eventbridge trigger which trigger the fetch emails lambda everyday at 12 am.
- TODO output the supervisor agent id/url

## Updates V2

- TODO the agents should be connected like this:
  - Supervisor agent is the one who will get invoked from the fetchEmails lambda.
  - the other agents are collaborators. Supervisor agent will invoke them via the system prompt but add the multi-agent configurations for the agents appropriately.
  - update all the agents to use amazon nova model
  - keep placeholders for instructions field of all the agents.

## Updates V3

- TODO refactor the code
  - foundation modal should come from a constant
  - try to define common action groups for duplicated ones and reuse them
  - use constants for function names in action groups
  - create new md files for agent instructions and read the input the instruction field for agents from them
