# ADR-0009 Use Evidence-Gated AI Assistance for Architecture Work

Status: accepted

## Context

The capstone team wants faster alternative exploration and artifact drafting without transferring decision authority or restricted data to an assistant. Generated material can be fluent, unsupported, stale, or unsafe.

## Decision

Use AI only inside the workflow defined by `ai-assistance-policy.md`: bounded task, minimized approved context, explicit claims and evidence, deterministic validation, qualified review, and human approval. Preserve a manual path.

## Alternatives

- Prohibit assistance entirely.
- Allow individual use without a common evidence gate.
- Delegate architecture recommendations and repository actions to an autonomous agent.

## Consequences

The team gains faster candidate generation and incurs evaluation, review, provenance, workspace, and incident-response work. Assistance cannot approve an ADR or execute production changes.

## Validation and Revisit Triggers

Sample accepted artifacts, track unsupported claims and rework, and rehearse disablement. Revisit when tool permissions, data classification, consequence class, model route, or organizational policy changes.
