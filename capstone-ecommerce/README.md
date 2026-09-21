# Capstone: Distributed Cloud-Native E-commerce System

This folder contains the running capstone case study for *Let Us Go Further!*.

The capstone starts with a business problem and gradually evolves into a Go-based cloud-native architecture.

## Initial Business Capabilities

- Product catalog
- Inventory
- Cart
- Order management
- Payment
- Notification
- Search
- Customer profile
- Admin operations

## How the Capstone Evolves

- Chapter 1: Problem statement and business capability map
- Chapter 2: Go runtime implications for component and service design, without
  fixing the final boundary
- Chapter 3: Business needs and architecture drivers
- Chapter 4: Service boundaries, hybrid communication, and durable events
- Chapter 5: Container and Kubernetes deployment contract
- Chapter 6: Data ownership, outbox, projections, and consistency
- Chapter 7: Identity, authorization, secrets, and trust boundaries
- Chapter 8: evidence contracts, service objectives, and incident navigation
- Chapter 9: payment resilience, overload containment, and reconciliation
- Chapter 10: workload, resource, scaling, capacity, and cost decisions
- Chapter 11: architecture documentation index, decision lifecycle, and ADR-0008
- Chapter 12: payment architecture review and stakeholder communication plan
- Chapter 13: evidence-gated AI assistance policy and architecture review
- Chapter 14: bounded, read-only support assistant architecture
- Appendix: integrated final case study

## Start Here

Begin with:

```text
docs/problem-statement-template.md
```

Follow the decision chain through ADR-0001 in the Chapter 3 companion folder,
then the proposed ADRs under `docs/` for Chapters 4 and 6–11. Use
`docs/architecture-documentation-index.md` as the current capstone navigation
entry point.
