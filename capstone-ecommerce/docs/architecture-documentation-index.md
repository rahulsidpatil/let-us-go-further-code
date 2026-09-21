# Capstone Architecture Documentation Index

Status: proposed

Owner: capstone architecture

Scope: current book capstone through Appendix A

## Orientation

| Artifact | Audience | Status | Authority | Owner |
|---|---|---|---|---|
| `problem-statement-template.md` | product and engineering | current teaching baseline | approved exercise input | product and architecture |
| `initial-business-capability-map.md` | product and engineering | current teaching baseline | capstone capability model | product and architecture |
| `checkout-architecture-drivers.md` | decision participants | current | architecture-driver record | architecture |

## Decision Chain

| Decision | Scope | Status | Owner |
|---|---|---|---|
| `../../chapter-03-designing-from-business-needs/adr-0001-checkout-flow-style.md` | checkout flow style | proposed | architecture and Order |
| `adr-0002-boundaries-and-communication.md` | service boundaries and communication | proposed | service owners |
| `adr-0003-data-ownership-and-consistency.md` | data truth and consistency | proposed | data and service owners |
| `adr-0004-identity-and-trust.md` | identity and trust boundaries | proposed | security and service owners |
| `adr-0005-observability-and-service-objectives.md` | evidence and user objectives | proposed | service and operations owners |
| `adr-0006-payment-resilience-and-overload.md` | payment failure and overload | proposed | Order, operations, and product |
| `adr-0007-capacity-performance-and-cost.md` | capacity and cost | proposed | service, platform, and finance |
| `adr-0008-architecture-documentation-system.md` | documentation authority and lifecycle | proposed | architecture and service owners |
| `adr-0009-ai-assisted-architecture-work.md` | evidence-gated architecture assistance | accepted | architecture decision owners |
| `adr-0010-read-only-ai-support-assistant.md` | grounded support capability | proposed | Product, Support, Security, Platform, and Order |

## Contracts and Operational Evidence

- Deployment contract: `order-api-deployment-contract.md`
- Payment architecture review: `payment-architecture-review-record.md`
- Stakeholder communication: `stakeholder-communication-plan.md`
- AI-assistance policy: `ai-assistance-policy.md`
- AI support readiness review: `ai-support-readiness-review.md`
- Canonical Chapter 8 evidence model, Chapter 9 payment state model, and Chapter 10 capacity model: linked from their chapter diagram registers.
- API and event contract files: gap to be completed with the final capstone implementation.
- Restricted provider escalation and credential procedures: not stored in this public teaching repository; owner is the operational payment function in a real deployment.

## Review Triggers

Review this index and affected artifacts when ownership, public contracts, payment-provider semantics, deployment or trust boundaries, data classification, recovery objectives, repository layout, AI model route, instructions, retrieval sources, tool access, or capability consequence changes.

## Integrated Closeout

Appendix A in *Let Us Go Further!*
integrates this decision chain, states the remaining production-evidence gaps,
and supplies the final architecture review and reproducibility walkthrough.
