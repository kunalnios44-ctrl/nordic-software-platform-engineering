# Software Supply Chain Security

## Objective

Protect source, dependencies, build workflows, and release artifacts against tampering and vulnerable components. This defines target controls; it does not claim signing, provenance, or automated scanning is configured.

## Source and review

- Protect the default branch and review security-sensitive changes.
- Keep changes small and traceable to an engineering objective.
- Review workflow permissions, third-party actions, dependency updates, and release scripts.
- Use least-privilege CI permissions; grant write access only where required.
- Pin third-party actions to immutable commit SHAs where practical.

## Dependencies

- Prefer maintained upstream dependencies.
- Review go.mod and go.sum changes; do not update dependencies blindly.
- Run go mod verify and the repository build and test suite.
- Generate and retain an SBOM for release artifacts when release automation exists.
- Scan direct and transitive dependencies; triage by severity, exploitability, reachability, and exposure.

## Build and artifact integrity

- Build from reviewed source at a recorded commit.
- Keep build credentials out of source and logs; use narrowly scoped CI credentials.
- Separate test permissions from release permissions.
- For release automation, add artifact checksums, provenance attestations, and signing with verifiable identities.
- Restrict who can publish releases and overwrite artifacts.

## Container images

- Use maintained minimal base images and pin versions or digests.
- Scan images before publication and record scanner version/database.
- Never embed secrets in image layers or build arguments.
- Publish only images built from reviewed commits; retain image digest and provenance.

## Incident handling

For a suspected compromised dependency, action, builder, or artifact: pause affected releases, identify impacted commits and digests, revoke exposed credentials, rebuild from known-good source, publish corrected artifacts, and record lessons learned.

## Evidence checklist

- [ ] Dependency manifest and checksum review
- [ ] Dependency and container scan results
- [ ] SBOM attached to release
- [ ] Build provenance linked to source commit
- [ ] Artifact signature and verification instructions
- [ ] Restricted release permissions
- [ ] Response procedure for compromised dependencies or artifacts
