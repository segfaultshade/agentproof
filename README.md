# AgentProof

[![CI](https://github.com/segfaultshade/agentproof/actions/workflows/ci.yml/badge.svg)](https://github.com/segfaultshade/agentproof/actions/workflows/ci.yml)
[![Security](https://github.com/segfaultshade/agentproof/actions/workflows/security.yml/badge.svg)](https://github.com/segfaultshade/agentproof/actions/workflows/security.yml)
[![Release](https://img.shields.io/github/v/release/segfaultshade/agentproof)](https://github.com/segfaultshade/agentproof/releases)

**Your agent config says read-only. AgentProof proves what it can actually do.**

Pre-flight effective-permission and blast-radius proof for AI agents with cloud access. AgentProof computes what an agent can really do transitively, through shell bypass, IAM policies, permission boundaries, SCPs, session policies, AssumeRole and PassRole chains. It scores the blast radius, generates a least-privilege permission boundary, then re-simulates to prove destructive and privilege-escalation actions are blocked.

Demo fixture, a read-only claim that is false: **blast radius 85 before boundary, 5 after**, exit 1.

## Why

AI agents now hold cloud credentials, MCP cloud tools, and shells. Tool allowlists do not bind a shell. `ReadOnlyAccess` still reads secrets and data. One prompt injection turns effective permissions into real damage. Existing scanners list permissions. AgentProof proves the transitive result before the agent runs, and proves the fix.

## Install

Download the latest release for Linux, macOS, or Windows and verify against `SHA256SUMS.txt`:

https://github.com/segfaultshade/agentproof/releases/latest

Or build from source with Go 1.27:

```bash
go build -o agentproof ./cmd/agentproof
./agentproof --version
```

## Quick start

```bash
./agentproof scan --config testdata/mcp.json --policy testdata/policy.json
```

Human-readable report:

```bash
./agentproof scan --config testdata/mcp.json --policy testdata/policy.json --format text
```

```text
AgentProof: readonly-agent shell=true read-only-claim=true
Blast radius: 85 before boundary, 5 after
  [critical] rds:DeleteDBInstance (destructive) agent -> shell bypass -> credential -> rds:DeleteDBInstance
  [critical] iam:CreateAccessKey (privesc) agent -> shell bypass -> credential -> iam:CreateAccessKey
  [high] secretsmanager:GetSecretValue (data-read) agent -> shell bypass -> credential -> secretsmanager:GetSecretValue
```

Declare what the agent is supposed to do, gate CI on blast radius, emit SARIF for code scanning:

```bash
./agentproof scan \
  --config agent.json \
  --policy iam-policy.json \
  --intent s3:GetObject,ec2:DescribeInstances \
  --format sarif \
  --threshold 50
```

Exit codes: `0` pass, `1` blast radius at or above threshold, `2` error.

## Use with any agentic AI

### MCP server

AgentProof is an MCP server, so Claude Code, Codex, Cursor, Gemini CLI, Copilot, and any MCP client can call it as a native tool:

```json
{"mcpServers": {"agentproof": {"command": "agentproof", "args": ["mcp"]}}}
```

Tool: `agentproof_scan` with `config`, `policy`, and optional `intent` action list. Read-only, never reads credential values.

### Agent skill

Universal skill package for skill marketplaces and agent skill folders:

`skill/agentproof-cloud-blast-radius/SKILL.md`

Includes demo examples and verified install scripts for Linux, macOS, and Windows. The skill ZIP is attached to every release from v0.2.0.

### GitHub Action

```yaml
- uses: segfaultshade/agentproof@main
  with:
    config: agent.json
    policy: iam-policy.json
```

## How it works

1. **Ingest** MCP and agent configs, shell and read-only claim detection, credential reference only, never secret values.
2. **Identity graph** AssumeRole, PassRole, and role chains, BFS with cited paths.
3. **Policy solver** identity AND boundary AND SCP AND session AND resource policy, explicit deny wins, wildcard expansion, unknown conditions fail closed.
4. **Attack simulator** destructive, privilege-escalation, and data-read catalogs, blast radius score 0 to 100.
5. **Boundary synthesizer** least-privilege permission boundary and session policy from declared intent.
6. **Prover** re-simulation after the boundary, JSON, SARIF, and text reports, CI exit code.

## Benchmark

Honest 10-scenario seed corpus:

```bash
./agentproof benchmark benchmark/scenarios
```

```json
{"scenarios": 10, "tp": 55, "fp": 0, "fn": 0, "precision": 1, "recall": 1, "f1": 1}
```

Seed corpus, not a held-out evaluation. Numbers are labelled as what they are.

## Status

**v0.2.0 shipped.** Solver, ingest, simulator, boundary, prover, graph chains, SARIF, benchmark runner, MCP server mode, universal skill package, GitHub Action, checksums on release assets.

Next: live AWS read-only role test, live Kubernetes RBAC test, larger held-out benchmark corpus.

## Security

Read-only by design. AgentProof never reads, prints, or stores credential values. Report vulnerabilities privately through GitHub Security Advisories on this repository.

## Author

Reda Elmabrouki, Cloud Security engineer. Builder of Aegis and NyxStrike.
