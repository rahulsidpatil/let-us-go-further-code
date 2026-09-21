# Order API Deployment Contract

- Artifact: one scanned image digest promoted between environments.
- Process: numeric non-root UID/GID 65532, graceful termination within 10 seconds.
- Configuration: validated at startup; no credentials in image or repository.
- Health: `/livez` reports process health; `/readyz` controls traffic admission.
- Capacity: resource requests and replica policy revised from load evidence.
- Rollout: replacement is successful only after readiness and smoke checks.
- Evidence: test results, image digest, scan decision, manifest validation, and
  rollout status are retained with the release.

The lab manifest contains teaching defaults, not production sizing.
