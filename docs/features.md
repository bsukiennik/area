# FEATURES

This document presents our selection of features to implement in the AREA.

> **M**: The number of members in your group. <br>
> **S**: The total number of server services available to both clients. <br>
> **A**: The total number of Actions supported across all services. <br>
> **R**: The total number of REActions supported across all services. <br>
> **D**: The total estimated difficulty of additional features selected by your group. <br>

```
    S ≥ 1 + M , at least half of them requiring the user to grant access through OAuth2
    A + R ≥ 2 ∗ M + 2
    D ≥ 2 ∗ M
```

In our case we must deliver:
- At least 5 services, with at least 3 that use OAuth2 as an authentification protocol
- At least 10 actions and 10 reactions
- At least 8 difficulty points

## Services

### Github

Github will use OAuth2

Examples:
Action: The creation of a new pull request
Reaction: The approval of a pull request

### Discord

Discord will use OAuth2

Examples:
Action: reception of a message
Reaction: send a message

### Google

Google will use OAth2

Examples:
Action: reception of a mail
Reaction: new event in the google calendar

### OpenWeatherMap

Examples:
Action: bad weather
Reaction: export data

<!-- TODO verify this -->
### LibreTranslate

Examples:
Action: new word added
Reaction: return a translation

## Selected Additional Features

All features chosen here are more described in the [subject](../subject/area-additional_features.pdf).

### SYS-RELEASE - Release automation
Create a github release at each commit on main, everything automated.

**2 difficulty points**

---
### SYS-HEALTH - Health checks 
A ```/health``` on the server that returns each dependency's health separately. The database container can be stopped by a failing status.

**1 difficulty points**

---
### ENG-ADMIN - Administration area
Create an adminsitrator tab to manage other users and services. This tab can only be reached by an administrator user.

**2 difficulty points**

---
### SEC-AUTH - Authentication hardening
Enhance the authentication protocol.

As it is a SEC feature it needs to follow certain contraints that can be view [here](../subject/area-security_evidence.pdf).

**2 difficulty points**

---
### SYS-K8S - Container orchestration
Create a kubernetes deployement script for our app.

**3 difficulty points**

---
### ENG-ADR - Architecture decision records
Create documentation that records all architectural decisions and when each one was made.

**1 difficulty point**

---
### All these features take us to a grand total of 11 difficulty points

## Status at Milestone 2

| Feature | Points | Owner | Status | Note |
|---|---|---|---|---|
| `SYS-RELEASE` | 2 | Alexandre | Started | No release automation yet |
| `SYS-HEALTH` | 1 | Sacha | Implemented | `GET /health` reports database, hook worker, Discord Gateway (when configured) and GitHub/Discord OAuth API reachability separately; bounded parallel checks (< 1 s), no secrets; Compose backend healthcheck calls `/health` |
| `ENG-ADMIN` | 2 | Sacha | Implemented | Seeded admin, `/admin/*` role-gated API and tab, disable users/services, safe AREA inspection, append-only audit log |
| `SEC-AUTH` | 2 | Sacha, Bastien | Partial | bcrypt, JWT and OAuth exist; no reproducible security-evidence package |
| `SYS-K8S` | 3 | Bastien | Started | No Kubernetes manifests |
| `ENG-ADR` | 1 | all | Partial | Comparisons, architectural questions and architecture overview exist; formal dated ADRs and change analysis pending |

