# Releasing a generated Goravel package

1. Give the package its real module path and public API, and replace or remove example domain behavior.
2. Confirm the dependency floor and compatibility matrix against released Goravel source. Test the package and its actual workbench with `make verify` and `make -C workbench verify`.
3. Generate a fresh package from the template and verify that renamed result when changing template machinery.
4. Review installation, publishing, application override precedence, migration history and non-destructive uninstall. Record any platform/database/browser limitations.
5. Update CHANGELOG.md, commit the tested state, and review CI results for that exact commit.
6. Create an explicit semantic-version Git tag and release notes when the package is ready for consumers. A push or green test run does not create a release automatically.

Use Go module semantic import versioning for a future major version v2 or later. Explain migrations and API changes before consumers upgrade. Pin important dependencies, review updates and avoid committing credentials, local databases, application logs or generated binaries.

The template workflow does not automatically merge dependency pull requests, push changelog commits, or publish releases. Repository access settings and release publication are managed separately from the package's MIT license.
