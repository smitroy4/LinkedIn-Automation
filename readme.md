# LinkedIn Automation – Technical Proof of Concept

> **DISCLAIMER – EDUCATIONAL USE ONLY**
>
> This project is a technical proof-of-concept created exclusively for educational and evaluation purposes.
> Automating LinkedIn violates LinkedIn’s Terms of Service.
> This tool **must not** be used on real accounts or in production environments.

---

## Overview

This project demonstrates advanced browser automation techniques using **Go** and the **Rod** library.
The focus is on:

- Human-like behavior simulation
- Anti-detection / stealth engineering
- Clean, modular Go architecture
- Defensive automation practices

The goal is **not** to automate LinkedIn at scale, but to showcase the engineering skills required to build such systems responsibly.

---

## Key Features

### Browser Automation
- Chrome automation using Rod (CDP-based)
- Explicit browser lifecycle management
- Session reuse via cookie persistence

### Authentication (PoC-safe)
- Environment-variable-based credentials
- Cookie-based session reuse
- Detection of login failures and security checkpoints (2FA, captcha)
- No bypass attempts

### Stealth & Anti-Detection Techniques

This project implements **10+ stealth techniques**, including all mandatory requirements:

#### Mandatory
- Human-like mouse movement using Bézier curves
- Randomized timing patterns (think time, micro pauses, reading pauses)
- Behavioral realism (rate limiting, cooldowns, scheduling)

#### Additional
- Realistic typing simulation (per-character delays)
- Human-like scrolling with overshoot and back-scroll
- Activity scheduling (business hours + breaks)
- Rate limiting (hourly & daily quotas)
- Cooldowns after actions
- State persistence to prevent duplicate actions

## Environment Setup

This project uses environment variables for authentication.

Before running, create a `.env` file based on `.env.example`.

The application explicitly exits if credentials are missing.
This is intentional and demonstrates defensive automation behavior.


## Architecture

├── cmd/
│ └── app/ # Application entry point
│ └── main.go
│
├── internal/
│ ├── auth/ # Authentication & session handling
│ ├── browser/ # Browser lifecycle management
│ ├── config/ # Configuration loading
│ ├── stealth/ # Anti-detection & human behavior
│ ├── storage/ # State persistence (JSON)
│
├── configs/
│ └── config.yaml
│
├── .env.example
├── state.json # Generated at runtime
├── cookies.json # Generated at runtime
└── README.md