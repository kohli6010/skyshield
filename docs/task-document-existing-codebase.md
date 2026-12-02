# Task: Document the Existing SkyShield Codebase

The SkyShield project has already been scaffolded, and some application code has been implemented.

Your task is to inspect the existing codebase and create project-level and module-level agent instructions/documentation. This is a documentation-only task.

## 1. Inspect before writing

First inspect:
- Existing directory structure.
- Go modules and dependencies.
- Existing Go source files.
- Implemented domain models and loaders.
- Current application entry point.
- Existing configuration and environment variables.
- Claims, evidence and policy sample data.
- Existing README and documentation.

Understand what is implemented, partially implemented and not implemented.

**Do not assume the architecture or file structure from a proposed design. The existing codebase is the source of truth for implementation details.**

## 2. Create documentation

Create:

```text
AGENTS.md

.agents/
└── rules/
    ├── go-conventions.md
    ├── architecture.md
    └── ai-agent-guidelines.md

docs/
├── project-overview.md
├── business-requirements.md
├── solution-architecture.md
└── modules/
    ├── claims.md
    ├── evidence.md
    ├── policies.md
    ├── agent.md
    ├── assessment.md
    └── review.md
```

If equivalent documentation already exists, update it rather than creating duplicates.

## 3. Document actual implementation status

For every module, clearly distinguish:

- Implemented
- Partially implemented
- Planned
- Not yet started

Document actual functions, structs, packages and dependencies where relevant.

Do not describe planned functionality as implemented.

## 4. Business requirements

Preserve these agreed requirements:

- SkyShield is an AI-assisted flight insurance claims assessment prototype.
- AI generates recommendations, never final decisions.
- Allowed recommendations: APPROVE, REJECT, FORWARDED_TO_HUMAN.
- Every claim requires human review.
- Claims above $1,000 must always be escalated.
- Insufficient evidence must not automatically result in rejection.
- Clear policy exclusions can generate a REJECT recommendation, subject to human review.
- Historical reviewer decisions and notes must not enter the agent's assessment context.
- Go enforces deterministic business rules and validates model output.
- The agent interprets policies and evidence and produces structured, evidence-backed recommendations.

## 5. Agent instructions

AGENTS.md should:
- Explain the project and its business objective.
- Explain how to navigate the codebase.
- Point to relevant module documentation.
- Instruct agents to inspect existing implementations before changing code.
- Require small, focused changes.
- Discourage overengineering and unnecessary dependencies.
- Preserve Go modular monolith architecture.
- Require tests for meaningful changes.
- Prevent changes to business rules without explicit justification.

The modular rules should cover Go conventions, architecture boundaries and AI safety/business constraints.

## 6. Important restrictions

- Do not modify application source code.
- Do not rename or move existing files.
- Do not change dependencies.
- Do not introduce new infrastructure.
- Do not invent missing requirements.
- Record unresolved design decisions as open questions.
- Keep documentation concise and useful to future coding agents.

## 7. Final report

Provide:
1. Existing project structure.
2. Documentation files created or updated.
3. Implementation status of each module.
4. Architectural inconsistencies or risks discovered.
5. Open questions requiring a business or engineering decision.

Do not implement any new application functionality.
