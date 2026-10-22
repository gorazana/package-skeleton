# Upgrading to v0.2.0

Reusable package implementation now lives in `core/`. Consuming applications and the workbench retain their native `app/` directories.

| Previous package location | New package location |
| --- | --- |
| `app/services/` | `core/services/` |
| `app/models/` | `core/models/` |
| `app/actions/`, `app/queries/` | `core/actions/`, `core/queries/` |
| `app/http/` | `core/http/` |
| `app/providers/` | `core/providers/` |
| `app/console/commands/` | `core/console/commands/` |

When upgrading code that imports an implementation package, replace only the package module's `/app/` segment:

```go
// Before
import "github.com/acme/goravel-example/app/models"

// After
import "github.com/acme/goravel-example/core/models"
```

The module path, root provider, root constructors, `contracts/`, `facades/`, configuration keys, command signatures and migration signatures retain their existing names. Update direct implementation imports in application code, published custom providers and tests, then run both package and workbench checks.

Do not rename `workbench/app/`, a consuming application's `app/`, or its `app/providers` publication target. The native Goravel application layout remains unchanged. No database migration or data move is required for this source layout change.

New packages created with the initializer use `core/` automatically. Packages already generated from an older template are independent repositories: apply this source move deliberately to those packages and release their import-path change under their own version policy. Published v0.1.x tags remain available with their original layout.
