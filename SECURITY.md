# Security policy

Report vulnerabilities privately through this repository's GitHub Security tab when private reporting is enabled, or contact the repository owner privately. Do not include live credentials, student/customer information, or exploitable details in public issues.

Provide the affected commit/version, Go and Goravel versions, reproduction steps, expected behavior and impact. No response-time guarantee is implied by this initial template.

Published Go files and stubs are application-owned executable/developer resources. Only trusted application maintainers should edit or publish them. The package avoids overwriting published files unless force is explicitly requested, rejects unsafe resource names, and confines stub reads to the configured directory. Applications remain responsible for their endpoint authentication, authorization and input handling.

The workbench is a local development application with a development-only key. Do not use it as a production deployment template. Replace its development settings and apply the host application's security policies when integrating a package in production.
