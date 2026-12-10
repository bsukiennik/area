# API Endpoints

The AREA project being a Web project, multiple API endpoints are to be implemented.

## Documentation

A swagger endpoint will be defined on the following route: `/swagger/*any`, *any representing anything. The route will automaticaly redirect to `/swagger/index.html`.

## Authentication

Authentication is a requirement of this project.
The following routes will be implemented:
- `/register` -> POST register a user
- `/register/confirm` -> POST confirm a user account (email confirmation ?)
- `/login` -> POST login as user
- `/login/oidc` -> GET start OIDC login
- `/login/oidc/callback` -> GET complete OIDC login
- `/logout` -> POST logout

The ENG-ADMIN option is taken here, so the following routes will also be implemented:
- `/register/admin` -> POST register an admin
- `/login/admin` -> POST login as admin
- `/admin` -> GET administration area
- `/admin/users` -> GET inspect users
- `/admin/users/:id` -> PATCH disable a user
- `/admin/services` -> GET inspect services
- `/admin/services/:id` -> PATCH disable a service
- `/admin/audit` -> GET list administrative audit records

## Users

User related routes will be implemented:
- `/users/me` -> GET your profile
- `/users/me` -> PATCH modify your profile
- `/users` -> GET all users
- `/users/:id` -> GET a specific user
- `/users/:id` -> DELETE a user

## Services

Users will connect to external services. The following routes will be implemented:
- `/services` -> GET all services
- `/services/:id` -> GET specific service
- `/services/connections` -> GET all user services' connections
- `/services/:id/connect` -> POST connect to a service
- `/services/connections/:id` -> DELETE disconnect from a service
- `/services/:id/actions` -> GET available services Actions

## Node catalog

The workflow editor builds its node menus from the database:

- `/node-catalog` -> GET actions, conditions and reactions with their service

## Webhooks

Webhooks are necessary in this project. The following route will be implemented:
- `/webhooks/:service_id` -> POST receive a service event = Action

## Workflows

Users will subscribe to workflows, the following routes will be implemented:
- `/workflows` -> GET all workflows
- `/workflows` -> POST create a workflow
- `/workflows/:id` -> GET specific workflow
- `/workflows/:id` -> PATCH a workflow
- `/workflows/:id` -> DELETE a workflow
- `/workflows/:id/enable` -> POST enable a workflow
- `/workflows/:id/disable` -> POST disable a workflow
- `/workflows/:id/executions` -> GET history of specific workflow executions

These two routes are here in case we want to represent the workflows as nodes instead of specifying their types as triggers, conditions and reactions.
- `/workflows/:id/nodes` -> GET nodes of a workflow
- `/workflows/:id/nodes` -> PATCH nodes of a workflow

### Triggers

Triggers are at the root of a workflow. The following routes will be implemented:
- `/workflows/triggers` -> GET all triggers
- `/workflows/triggers` -> POST create a trigger
- `/workflows/triggers/:id` -> GET a specific trigger
- `/workflows/triggers/:id` -> PATCH a specific trigger
- `/workflows/triggers/:id` -> DELETE a specific trigger

### Reactions

Reactions are executed at the end of a workflow. The following routes will be implemented:
- `/workflows/reactions` -> GET all reactions
- `/workflows/reactions` -> POST create a reaction
- `/workflows/reactions/:id` -> GET a specific reaction
- `/workflows/reactions/:id` -> PATCH a specific reaction
- `/workflows/reactions/:id` -> DELETE a specific reaction

### Conditions

Conditions are what stops or authorizes a workflow to reach a reaction. They are optional. The following routes will be implemented:
- `/workflows/conditions` -> GET all conditions
- `/workflows/conditions` -> POST create a condition
- `/workflows/conditions/:id` -> GET a specific condition
- `/workflows/conditions/:id` -> PATCH a specific condition
- `/workflows/conditions/:id` -> DELETE a specific condition

## OAuth

- `/services/:id/connect/callback` -> GET complete service OAuth connection
