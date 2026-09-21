# Developer-to-Architect Checklist

## Business and Drivers

- [ ] Do I understand the business goal?
- [ ] Do I know the users and stakeholders?
- [ ] Have I identified the key quality attributes?
- [ ] Have I identified constraints, assumptions, and risks?

## Service and Data Ownership

- [ ] Do I know which capability this design supports?
- [ ] Do I know who owns the service or module?
- [ ] Do I know who owns the data?
- [ ] Do I know how other services access the data?

## Failure and Resilience

- [ ] Have I identified what can fail?
- [ ] Have I defined timeouts?
- [ ] Have I considered retries?
- [ ] Have I considered idempotency?
- [ ] Have I considered graceful degradation?

## Observability, Security, and Operations

- [ ] Have I defined useful logs, metrics, and traces?
- [ ] Have I considered authentication and authorization?
- [ ] Have I considered secrets and data protection?
- [ ] Can this service be deployed and rolled back safely?
- [ ] Can the team operate this design?

## Cost and Evolution

- [ ] Have I considered cost?
- [ ] Have I identified what we will not build yet?
- [ ] Have I documented important trade-offs?
- [ ] Can this design evolve?
