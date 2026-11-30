# ADDITIONAL FEATURES

This document presents our selection of additional features to implement in the AREA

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

## OAuth2 related service

To complete the number of OAuth2 authorization requiered we plan to implement services such as:
 - Gihub
 - Discord
 - Google

## Selected Features

### SYS-RELEASE
Release automation

**2 difficulty points**

---
### SYS-HEALTH
Health checks 

**1 difficulty points**

---
### ENG-ADMIN
Administration area

**2 difficulty points**

---
### SEC-AUTH
Authentication hardening

**2 difficulty points**

---
### SYS-K8S
Container orchestration

**3 difficulty points**

---
### ENG-ADR
Architecture decision records

**2 difficulty points**

---

### All these features take us to a grand total of 12 difficulty points
