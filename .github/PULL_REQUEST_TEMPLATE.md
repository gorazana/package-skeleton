## Purpose

What does this change achieve and why is it necessary?

## Package contract

- [ ] Native Goravel facilities reused where possible
- [ ] Public API, configuration and compatibility documented
- [ ] Generated package family and ownership modes affected are identified
- [ ] Migration, installation, published files and undo are reviewed

## Verification

- [ ] Unit tests and negative-path tests
- [ ] Generator fixtures and consumption smoke tests
- [ ] `go vet`, `go test -race`, and workbench verification
- [ ] CI results linked; tests not run are disclosed
- [ ] Documentation and changelog updated

### Test evidence

Commands and results (for example `make verify`, `make coverage`, `make -C workbench verify`):

### Coverage

| Scope | Before | After | Gate |
| --- | ---: | ---: | --- |
| Root module (`coverage/report.md`) | | | pass / FAIL / not run |
| Workbench (`coverage/workbench.md`) | | | pass / FAIL / not run / not applicable |

Uncovered code this change adds, and why:

### Security review

Permissions, tenancy, secrets, supply chain, replay and failure behavior:
