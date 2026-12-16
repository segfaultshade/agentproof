# AgentProof

[![CI](https://github.com/segfaultshade/agentproof/actions/workflows/ci.yml/badge.svg)](https://github.com/segfaultshade/agentproof/actions/workflows/ci.yml) [![Security](https://github.com/segfaultshade/agentproof/actions/workflows/security.yml/badge.svg)](https://github.com/segfaultshade/agentproof/actions/workflows/security.yml) [![Release](https://img.shields.io/github/v/release/segfaultshade/agentproof)](https://github.com/segfaultshade/agentproof/releases)

Pre-flight effective-permission and blast-radius proof for AI agents with cloud access.

Agent configs claim read-only. AgentProof proves what the agent can actually do transitively, through shell bypass, IAM policies, boundaries, SCPs, session policies, AssumeRole and PassRole chains, then generates a least-privilege permission boundary and re-simulates to prove destructive and privesc actions are blocked.

## Quick start

```bash
go build -o agentproof ./cmd/agentproof
./agentproof scan --config testdata/mcp.json --policy testdata/policy.json
```

Exit codes: 0 pass, 1 blast radius at or above threshold, 2 error.

Install from the [latest release](https://github.com/segfaultshade/agentproof/releases/latest) for Linux, macOS or Windows, verify against SHA256SUMS.txt, or build with Go 1.27.

Benchmark, honest seed corpus:

```bash
./agentproof benchmark benchmark/scenarios
```

## Architecture

Ingest, identity graph, policy solver, attack simulator, boundary synthesizer, prover. See docs/superpowers/specs/2026-12-08-agentproof-design.md and diagrams in Eraser and draw.io.

## Status

Shipped v0.1.0. Solver, ingest, simulator, boundary, prover, graph chains working with tests. Next: AWS live policy fetch, SARIF, a 10-scenario seed benchmark corpus.
