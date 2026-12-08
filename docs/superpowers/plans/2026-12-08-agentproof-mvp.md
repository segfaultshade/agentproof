# AgentProof Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build AgentProof v0.1.0, a Go CLI that proves AI agent cloud blast radius pre-flight and generates a tested permission boundary.

**Architecture:** Six stages, ingest, identity graph, policy solver, attack simulator, boundary synthesizer, prover. Deterministic solver, no AI in evaluation, fixtures first, AWS read-only APIs second.

**Tech Stack:** Go 1.27, aws-sdk-go-v2, gopkg.in/yaml.v3, embedded action catalog JSON, SARIF output.

**Spec:** docs/superpowers/specs/2026-12-08-agentproof-design.md

## Global Constraints

- Never use em dash character in any file or reply
- No production writes, read-only AWS APIs only
- Never log or store credential values, presence only
- Deterministic byte-identical report output
- Unknown condition keys fail closed and flagged

## Review Focus

- Malformed MCP config: clear error, exit 2, no panic
- Explicit deny vs allow conflict: deny wins, cited
- AssumeRole cycle: BFS terminates, cycle reported
- Wildcard action expansion: s3:Get* matches GetObject, not PutObject
- Boundary re-simulation: destructive blocked, declared intent still allowed

---

### Task 1: Scaffold and CLI
Files: go.mod, cmd/agentproof/main.go, internal/version/version.go
Interfaces: main parses scan subcommand, --config, --intent, --format, --fail-on
- [ ] Write failing test for version output
- [ ] Implement CLI skeleton, exit codes 0 pass, 1 findings, 2 error
- [ ] go test ./... passes, commit

### Task 2: Ingest parsers
Files: internal/ingest/mcp.go, internal/ingest/agent.go, internal/ingest/intent.go
Interfaces: ParseMCP(path) (AgentConfig, error), shell detection flag
- [ ] Fixture MCP configs, read-only claim with shell tool
- [ ] Parser tests malformed JSON error
- [ ] Implement, tests pass, commit

### Task 3: Policy solver
Files: internal/solver/solver.go, internal/solver/catalog.go, internal/solver/catalog.json
Interfaces: Evaluate(policies []Policy, action, resource string, ctx Context) Decision
- [ ] Table tests allow, explicit deny, boundary ceiling, SCP ceiling, wildcard
- [ ] Implement deny wins, implicit deny, condition subset
- [ ] Tests pass, commit

### Task 4: Identity graph
Files: internal/graph/graph.go
Interfaces: Build(principal) Graph, ChainsTo(action) []Chain
- [ ] Tests AssumeRole chain, PassRole Lambda, cycle termination
- [ ] Implement BFS depth limit 5, cited hops
- [ ] Tests pass, commit

### Task 5: Attack simulator
Files: internal/sim/catalog.yaml, internal/sim/sim.go
Interfaces: Simulate(graph, solver) []Finding, BlastRadius(findings) int
- [ ] Catalog destructive, privesc, data-read
- [ ] Tests read-only agent flagged secrets read and CreateAccessKey via shell
- [ ] Implement, tests pass, commit

### Task 6: Boundary synthesizer and prover
Files: internal/boundary/boundary.go, internal/prover/prover.go
Interfaces: Synthesize(intent) Policy, Prove(before, after) ProofReport
- [ ] Tests destructive blocked, intent allowed, remaining chains listed
- [ ] Implement, tests pass, commit

### Task 7: Reports and GitHub Action
Files: internal/report/report.go, action.yml, README.md
Interfaces: JSON, SARIF, terminal formats, deterministic ordering
- [ ] Golden file tests byte-identical
- [ ] Implement, tests pass, commit

### Task 8: Benchmark corpus
Files: benchmark/scenarios/, benchmark/run.go, docs/BENCHMARKS.md
Interfaces: 50 scenarios, adjudicated ground truth, precision recall speed
- [ ] Run benchmark, publish honest numbers
- [ ] Release v0.1.0 binaries, Docker, SHA256SUMS
