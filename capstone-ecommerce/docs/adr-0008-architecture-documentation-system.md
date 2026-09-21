# ADR-0008 Architecture Documentation System

Status: proposed

Date: 2026-09-20

Owners: capstone architecture and service owners

## Context

The capstone has accumulated business drivers, deployment contracts, and ADRs for boundaries, data, security, observability, resilience, and capacity. Readers need one current entry point without converting historical decisions or executable evidence into a monolithic specification.

The documentation must remain portable, reviewable with source changes, safe to distribute, and explicit about authority. Structural automation can find missing metadata and broken links but cannot prove semantic or production accuracy.

## Decision

Maintain `architecture-documentation-index.md` as the capstone entry point. Every current entry names its audience, owner, status, authority, and validation evidence. Keep editable diagram and document sources with the repository. Preserve accepted and superseded ADR history rather than rewriting earlier decisions.

Review documentation impact when a public contract, owner, deployment or trust boundary, data classification, dependency contract, recovery objective, or governing assumption changes. Keep restricted operational detail outside public artifacts and link its owner and access path from the index.

Run structural checks in the delivery workflow and perform semantic review with affected service, platform, security, product, and operational owners. Generated output does not become authoritative merely because it was produced automatically.

## Alternatives Considered

- Maintain one comprehensive design document. Rejected because it mixes audiences and creates a large drift surface.
- Treat code and configuration as the complete documentation. Rejected because they do not preserve business context, alternatives, risk acceptance, or operational intent.
- Rely on a central wiki without repository links or ownership. Rejected because changes would be difficult to review with implementation and historical authority would be unclear.

## Consequences

Teams must update links and affected artifacts with consequential changes. Owners must distinguish current, proposed, superseded, restricted, and generated information. The index adds maintenance work but reduces navigation time and exposes gaps. Structural checks may pass while semantics are wrong, so human review remains required.

## Validation and Revisit Triggers

- Run the Chapter 11 companion tests for ADR and index structure.
- Ask a new engineer to locate order truth, payment ambiguity behavior, error contracts, recovery evidence, and decision authority from the index.
- Revisit when repository layout, service ownership, publishing platform, access classification, or architecture-governance process changes.
