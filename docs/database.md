# Database

This project has to handle data in the backend and communicate it in the frontend. A database schema is needed.

Since we do not know everything we need yet, this document is temporary and is here to help.

## Users

Users are a must, they will be defined like that:

- id
- email
- username
- password (hashed)
- role (user - admin)
- active
- created_at
- updated_at

## Services

- id
- created_at
- updated_at
- name
- description
- enabled
- possible actions (text list)

## Services connections

- id
- user_id
- service_id
- external_account_id
- account_name
- access_token
- refresh_token
- expires_at
- created_at
- updated_at

## Workflows

- id
- created_at
- updated_at
- user_id
- name
- description
- trigger / action
- condition? (optional)
- reactions
- enabled

## Triggers

- id
- created_at
- updated_at
- description
- workflow_id
- service_id
- parameters (ex: service, event, config)

## Reactions

- id
- created_at
- updated_at
- description
- workflow_id
- service_id
- parameters (ex: )

## Conditions

- id
- created_at
- updated_at
- description
- workflow_id
- parameters (holding condition)

## Workflow execution

- id
- workflow_id
- status
- started_at
- finished_at
- error_message? (optional if no error)
- created_at