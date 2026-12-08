# Database

This project has to handle data in the backend and communicate it in the frontend. A database schema is needed.

Since we do not know everything we need yet, this document is temporary and is here to help.

The document present each fileds of teh database.

## Users

- id
- email
- username
- password (hashed)
- role (user - admin)
- active
- created_at
- updated_at

<!-- ## Services

- id
- created_at
- updated_at
- name
- description
- enabled
- possible actions (text list) -->

<!-- ## Services connections

- id
- user_id
- service_id
- external_account_id
- account_name
- access_token
- refresh_token
- expires_at
- created_at
- updated_at -->

## Actions

- id
- created_at
- updated_at
- name
- description
<!-- - service_id -->
<!-- - parameters (ex: service, event, config) -->

## Conditions

- id
- created_at
- updated_at
- name
- description
<!-- - parameters (holding condition) -->

## Reactions

- id
- created_at
- updated_at
- name
- description
<!-- - service_id -->
<!-- - parameters (ex: ) -->

## Workflows

- id
- created_at
- updated_at
- owner_id
- name
- description
- action
- condition (optional, no condition -> reaction_true)
- reaction_true 
- reaction_false

<!-- ## Workflow execution

- id
- workflow_id
- status
- started_at
- finished_at
- error_message? (optional if no error) -->
