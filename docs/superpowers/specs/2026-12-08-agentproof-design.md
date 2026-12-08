# AgentProof: Pre-Flight Effective-Permission and Blast-Radius Proof for AI Agents

Date: 2026-12-08
Status: Prototype architecture, awaiting Reda approval
Owner: Reda Elmabrouki, Obsidian Nightshade

## Intent

Nobody can prove what an AI agent with cloud credentials can actually do before it runs. Agent configs claim read-only, tool allowlists claim safety, reality is shell bypass, ReadOnlyAccess data reads, PassRole privesc chains, AssumeRole cross-account pivots. AgentProof computes transitive effective permissions, simulates destructive and escalation actions, generates a least-privilege permission boundary, and re-simulates to prove the attack actions are blocked.

## Goals

- Deterministic proof, cited evidence chains, no AI guessing in the solver
- Go CLI plus GitHub Action, AWS first, Kubernetes service account second
- Pre-flight gate: fail CI when agent blast radius exceeds declared intent
- Generate enforceable fix: permission boundary plus session policy, tested by re-simulation
- Reuse Aegis engine patterns: attack paths, SARIF, compliance mapping, benchmark discipline

## Non-goals

- Not an MCP gateway, no runtime proxy
- Not NHI inventory, not CSPM, not secrets scanner
- No production writes in MVP, read-only AWS APIs and policy simulation only
- No multi-cloud equivalence in MVP

## Approaches considered

1. Aegis module: fastest, reuses parsers and attack paths, but dilutes Aegis IaC identity and ties release cadence.
2. Standalone tool sharing Aegis libraries: clean category, own brand, own benchmark, slight duplication. Recommended.
3. SaaS platform first: best revenue surface, slowest, trust and credential hosting burden kills prototype speed. Rejected for MVP.

## Architecture

```
Agent config (MCP JSON, Claude Code, Cursor, Bedrock)
        |
        v
[1 Ingest] config parser, tool inventory, shell detection, credential resolver
        |
        v
[2 Identity Graph] principal, roles, AssumeRole edges, PassRole edges,
                   K8s SA to IRSA edges, resource policies
        |
        v
[3 Policy Solver] identity policies AND boundary AND SCP AND session
                  AND resource policy, explicit deny wins, condition keys
        |
        v
[4 Attack Simulator] destructive catalog, privesc catalog, data-read catalog,
                     BFS chains with cited hops, blast radius score
        |
        v
[5 Boundary Synthesizer] least-privilege boundary from declared intent
                         plus observed safe actions, deny destructive set
        |
        v
[6 Prover] re-run simulator with boundary applied, proof blocked or allowed,
           signed JSON report, SARIF, CI exit code
```

## Components

### 1 Ingest
Parsers: MCP server config, Claude Code settings, generic agent manifest YAML. Detect shell tool, filesystem tool, network tool. Resolve credential source: AWS profile, role ARN, OIDC, environment keys presence only, never values.

### 2 Identity Graph
Nodes: principal, role, policy, resource, K8s service account. Edges: can-assume, can-pass, can-create-key-for, can-update-function-with, can-create-pod-as. BFS with depth limit and cycle detection.

### 3 Policy Solver
Pure Go evaluator. Inputs: identity policies, permission boundary, SCPs, session policy, resource policy. Semantics: explicit deny wins, implicit deny default, condition keys aws:PrincipalOrgID, aws:SourceVpce, aws:RequestedRegion, aws:MultiFactorAuthPresent in MVP. Wildcard expansion against embedded AWS action catalog.

### 4 Attack Simulator
Catalogs versioned in repo:
- Destructive: rds:DeleteDBInstance, s3:DeleteBucket, ec2:TerminateInstances, iam:DeleteRole, kms:ScheduleKeyDeletion
- Privesc: iam:PassRole plus lambda:CreateFunction, lambda:UpdateFunctionCode, iam:CreateAccessKey, iam:AttachRolePolicy, sts:AssumeRole chains
- Data read: s3:GetObject, secretsmanager:GetSecretValue, ssm:GetParameter, kms:Decrypt, dynamodb:Scan
Each hit emits chain: agent, tool or shell, credential, role, action, resource, policy citation.

### 5 Boundary Synthesizer
Input declared intent manifest: allowed services, regions, resource prefixes, read or write. Output permission boundary JSON plus session policy JSON. Deny destructive and privesc sets explicitly.

### 6 Prover
Apply boundary in solver, re-run full catalog, diff allowed before and after. Report: blast radius score, chains blocked, chains remaining, proof artifact hash. Exit 1 if any critical chain remains.

## Data model

Principal, PolicyDocument, Statement, Edge, Chain, Finding, Boundary, ProofReport. All JSON serializable, deterministic ordering, byte-identical output like Aegis.

## MVP scope, 4 to 6 weeks

Week 1: ingest MCP config, AWS identity resolution, policy fetch read-only
Week 2: solver core, wildcard expansion, deny semantics, condition subset
Week 3: privesc and destructive catalogs, BFS chains, blast radius score
Week 4: boundary synthesis, prover, JSON and SARIF reports, GitHub Action
Week 5: benchmark corpus, 50 agent scenarios, precision and recall vs manual ground truth
Week 6: docs, demo, release v0.1.0

## Benchmark discipline

Same as Aegis: held-out scenarios, adjudicated ground truth, false positive and false negative rates published honestly, speed median reported. Competitors: Access Analyzer, Wiz AI-SPM public claims, manual review.

## Risks

- AWS condition key long tail: MVP subset, unknown conditions fail closed and flagged
- Wiz Red or AWS native encroachment: neutral proof layer, cross-agent, open source CLI
- MCP standard shifts: parser adapters isolated per agent type

## Success criteria

Demo in 60 seconds: read-only agent proven able to read prod secrets and create admin key via shell, boundary generated, re-simulation proves blocked, CI gate fails before fix and passes after.
