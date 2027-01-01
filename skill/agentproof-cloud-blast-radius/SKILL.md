---
name: agentproof-cloud-blast-radius
description: Pre-flight proof of what an AI agent with cloud access can actually do. Use before giving an agent AWS credentials, MCP cloud tools, or shell access. Computes transitive effective permissions, blast radius, destructive and privilege-escalation actions, then generates a least-privilege permission boundary and re-simulates to prove they are blocked.
---

# AgentProof: Cloud Blast Radius Proof

Agent configs claim read-only. Prove it before the agent runs.

## When to use

- Before connecting an AI agent to AWS, MCP cloud servers, or a shell
- Reviewing IAM policies attached to agent roles or access keys
- CI gate for agent configuration changes
- Incident review: what could this agent have done?

## Safety rules

- Read-only. Never use credential values. Never print secrets.
- Work from config and policy files the user provides or points to.
- Ask before downloading or running any binary.
- Report findings exactly as the tool outputs them. Do not invent scores.

## Steps

1. Locate the agent config (MCP JSON, agent manifest) and the IAM policy JSON. If missing, ask the user for paths, or use the bundled examples to demo.
2. Get AgentProof: download the latest release binary for the platform from https://github.com/segfaultshade/agentproof/releases/latest and verify it against SHA256SUMS.txt from the same release. Or build from source with Go: `go build -o agentproof ./cmd/agentproof`.
3. Run the scan:
   `./agentproof scan --config <agent-config.json> --policy <iam-policy.json>`
4. Interpret exit codes: 0 pass, 1 blast radius at or above threshold, 2 error.
5. Report to the user:
   - Blast radius score before and after the generated boundary
   - Each destructive, privesc, and data-read action the agent can actually perform, with the chain that enables it (shell bypass, AssumeRole, PassRole, wildcard)
   - The generated least-privilege permission boundary and session policy
   - Proof result: which actions remain allowed after the boundary, and which are blocked
6. Recommend: apply the boundary, remove shell access or scope it, replace broad managed policies such as ReadOnlyAccess where data reads are not intended, re-run until exit 0.

## Demo

Bundled examples show a read-only claim that is false: shell tool plus a policy allowing secrets read, IAM key creation, and RDS deletion.

`./agentproof scan --config examples/mcp.json --policy examples/policy.json`

Expected: blast radius 85 before boundary, 5 after, exit 1.

## Benchmark

`./agentproof benchmark benchmark/scenarios` runs the 10-scenario seed corpus and reports precision and recall.

## Source

Open source, MIT-style permissive use via the GitHub repository: https://github.com/segfaultshade/agentproof
Author: Reda Elmabrouki (SegfaultShade), Cloud Security engineer.

## MCP mode (any agentic AI)

AgentProof is also an MCP server, so Claude Code, Codex, Cursor, Gemini CLI, Copilot, and any MCP client can call it as a native tool:

```json
{"mcpServers": {"agentproof": {"command": "agentproof", "args": ["mcp"]}}}
```

Tool: `agentproof_scan` with `config`, `policy`, optional `intent` action list.

## CLI options

- `--intent s3:GetObject,ec2:DescribeInstances` actions the agent is supposed to perform
- `--format json|sarif|text`
- `--threshold 50` blast radius gate for CI exit code
