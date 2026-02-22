# Contributing to NYT API Client

First off, thank you for considering contributing to the NYT API Go Client! It's people like you that make OSS great.

## Getting Started

1. Fork the repository and uniquely name your branch (e.g., `feat/add-new-endpoint`, `fix/cache-bug`).
2. Make sure you have Go 1.25+ installed.
3. This project uses [Task](https://taskfile.dev) (`Taskfile.yml`) to manage builds, tests, and formatting. You can install it, or just read the commands in the `Taskfile.yml`.

### Development Workflow

You can see all available commands by running `task`. Here are the most common ones:

- **Install dependencies:** `task setup` 
- **Format code:** `task fmt`
- **Run all tests:** `task test`
- **Build binaries:** `task build`

### Project Structure

This repository is a monorepo containing multiple Go modules:
- `/api`: The core, rate-limited Go client for the NYT APIs.
- `/mcp-server`: The Model Context Protocol server.
- `/cmd/web`: The web interface and server.

Please make sure you run `task test` before opening a pull request, as our CI/CD pipeline runs tests against *all* modules.

## How to Submit a Pull Request

1. Commit your changes. 
2. Push your branch to your fork.
3. Open a Pull Request! Please fill out the PR template to the best of your ability.

## Good First Issues

If you're looking for a place to start, check the issues tab and look for the `good first issue` label. These are typically small additions like missing filters, typos, or documentation updates.
