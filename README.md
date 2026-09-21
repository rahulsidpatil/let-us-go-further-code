# Let Us Go Further Companion Code

This is the reader-facing companion repository for *Let Us Go Further!:
Designing Cloud-Native Systems with Golang-based Architecture* by Rahul Sid
Patil.

The repository contains tested Go examples, hands-on chapter exercises,
architecture templates, and the evolving distributed e-commerce capstone. It
supports the book; it is not a production application or a cloud-provider
tutorial.

Canonical repository:
<https://github.com/rahulsidpatil/let-us-go-further-code>

## Get Started

```bash
git clone https://github.com/rahulsidpatil/let-us-go-further-code.git
cd let-us-go-further-code
make validate
```

The complete validation runs the tests and static analysis for every Go module.
Individual chapter READMEs contain the smaller commands needed for each lab.

## Chapter Guide

| Book section | Companion location | Material |
|---|---|---|
| Chapter 1 | [`chapter-01-go-architect-journey/`](chapter-01-go-architect-journey/) | Growth map and architecture checklist |
| Chapter 2 | [`chapter-02-go-internals/`](chapter-02-go-internals/) | Runtime, bounded concurrency, cancellation, and benchmarks |
| Chapter 3 | [`chapter-03-designing-from-business-needs/`](chapter-03-designing-from-business-needs/) | Business brief, stakeholder template, and ADR-0001 |
| Chapter 4 | [`chapter-04-microservices-and-event-driven-design/`](chapter-04-microservices-and-event-driven-design/) | Event envelope and idempotent consumer |
| Chapter 5 | [`chapter-05-infrastructure-as-code-and-containerized-go/`](chapter-05-infrastructure-as-code-and-containerized-go/) | Go service, container, Kubernetes manifest, and local Terraform fixture |
| Chapter 6 | [`chapter-06-data-architectures-in-go-systems/`](chapter-06-data-architectures-in-go-systems/) | Atomic order/outbox model and schema |
| Chapter 7 | [`chapter-07-secure-cloud-native-architectures/`](chapter-07-secure-cloud-native-architectures/) | Claims and resource policy |
| Chapter 8 | [`chapter-08-observability-for-go-architects/`](chapter-08-observability-for-go-architects/) | Bounded evidence recorder |
| Chapter 9 | [`chapter-09-resilience-engineering-in-go-systems/`](chapter-09-resilience-engineering-in-go-systems/) | Retry and concurrency policies |
| Chapter 10 | [`chapter-10-performance-and-cost-aware-architecture/`](chapter-10-performance-and-cost-aware-architecture/) | Correctness tests and reproducible benchmarks |
| Chapter 11 | [`chapter-11-documenting-architectures-that-work/`](chapter-11-documenting-architectures-that-work/) | Architecture-document structure validator |
| Chapter 12 | [`chapter-12-soft-skills-for-go-solution-architects/`](chapter-12-soft-skills-for-go-solution-architects/) | Review and stakeholder templates |
| Chapter 13 | [`chapter-13-architecting-with-ai-assistance/`](chapter-13-architecting-with-ai-assistance/) | Evidence gate for AI-assisted decisions |
| Chapter 14 | [`chapter-14-ai-native-architectures-with-go/`](chapter-14-ai-native-architectures-with-go/) | Bounded, provider-neutral AI gateway |
| Capstone and Appendix | [`capstone-ecommerce/`](capstone-ecommerce/) | Integrated decisions and architecture records |

## Validation and Platform Scope

Examples and code snippets presented as runnable are verified in isolated
local or on-premises sandbox environments. No public-cloud account or managed
cloud service is required unless a chapter explicitly states otherwise.

The exercises demonstrate portable Go and architecture principles rather than
teach a cloud provider or vendor platform. Sandbox validation confirms the
documented learning path, not production readiness. Before adopting an example,
adapt and validate it against your organization's platform, security, identity,
networking, reliability, compliance, cost, and operational controls.

## Validated Toolchain and Compatibility

The repository distinguishes a declared compatibility requirement from the
exact environment used for the latest complete validation. A declared range is
the reader-facing requirement encoded in source. A validated version is
reproducibility evidence, not a claim that it is the only supported version.

The following environment was validated on 2026-09-21:

| Tool or platform | Declared compatibility | Validated version | Use in the exercises |
|---|---|---|---|
| Go | Go modules declare `go 1.22` | Go 1.26.0 | Builds, tests, race-tests, and vets the runnable Go examples |
| Go container builder | Chapter 5 selects the Go 1.26 Bookworm image family | `golang:1.26-bookworm` | Builds the Chapter 5 order API image |
| Docker Engine | No minimum version is declared | 29.7.2 | Builds and inspects the local Chapter 5 image |
| kind | No minimum version is declared | 0.33.0 | Creates the disposable Chapter 5 cluster |
| Kubernetes | Manifests use the stable APIs recorded in the chapter fixture | 1.37 | Runs the Chapter 5 deployment and service |
| kubectl | Use a client compatible with the target cluster | 1.36.1 | Applies manifests and verifies rollout and probes |
| Terraform CLI | `>= 1.6, < 2.0` | 1.16.3 | Runs formatting, validation, plan, apply, state inspection, and destroy locally |

The Go 1.22 declarations are the module-language compatibility baseline; Go
1.26.0 is the toolchain used for the recorded validation. The Chapter 5 image
builder is selected separately and intentionally uses the Go 1.26 image family.

PostgreSQL, Kafka-compatible logs, Redis, document databases such as MongoDB,
and OAuth/OIDC identity providers appear as architecture choices or bounded
interfaces. The current companion does not run version-specific integrations
for those products, so no product version is represented as validated. Where a
lab uses an in-memory fixture or built-in Terraform resource, its README and
the book state that boundary explicitly.

Chapters 8–11, 13, and 14 use standard-library fixtures and the same Go 1.22
module baseline. Chapter 12 contains Markdown templates. The AI examples use
deterministic local fakes; they require no external model, vector database, or
network service.

## Repository Policy

- Treat each chapter folder as an independently understandable teaching unit.
- Keep cross-chapter architecture decisions under `capstone-ecommerce/`.
- Do not treat examples as universal production defaults.
- Do not commit credentials, local Terraform state, profiles, or generated
  binaries.
- Report book or code corrections through the repository issue tracker; see
  [`CONTRIBUTING.md`](CONTRIBUTING.md).

This repository is licensed under the terms in [`LICENSE`](LICENSE).
