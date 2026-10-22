# Model factories

Place package model factories here when adding database-backed features. Keep them associated with their models and the application's chosen Goravel ORM driver. Import and invoke them explicitly in tests or seeders; directory placement does not register a factory.

The base example uses an explicit create action in `core/actions/` and a real SQLite feature test in the workbench. See [package architecture](../../docs/ARCHITECTURE.md).
