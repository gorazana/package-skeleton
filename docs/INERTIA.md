# Optional Goravel Inertia integration

The core extension and its workbench use Goravel directly. A package needs Inertia only when it delivers an application-facing Vue/React page or another Inertia feature.

## Verified stable baseline (21 October 2026)

The tagged `github.com/goravel/inertia v1.18.0` requires Go **1.26.1**, Goravel framework v1.18.0 and petaki/inertia-go v1.15.0. The core framework's declared floor is Go 1.25.0. Keep the extra dependency/toolchain requirement in an optional integration module or a consciously upgraded host.

The stable tag's root Go package is `goravelinertia`. Its facade is imported from `github.com/goravel/inertia/facades`. Current master uses a different root package name and generates an application facade; those master conventions must not be assumed for the stable tag.

Sources: [tagged module](https://github.com/goravel/inertia/blob/v1.18.0/go.mod), [tagged setup](https://github.com/goravel/inertia/blob/v1.18.0/setup/setup.go), [tagged facade](https://github.com/goravel/inertia/blob/v1.18.0/facades/inertia.go).

## Integration approach

Install the chosen tagged adapter in a dedicated consuming application and use its native provider. Add session middleware before Inertia on the web route group. Keep API routes separate. Use request-aware shared props for user-specific data; a static shared value must not capture one user's information for every request.

The adapter's separate `inertia:install` command scaffolds a complete frontend/demo surface. It writes frontend/controller/configuration files, changes or offers route files, and removes the welcome view. It is therefore an explicit application operation, not a default step of this package installer.

The tagged frontend manifests use Inertia v3 clients, Vite 6 and Vue/React plugins whose engines require Node `^20.19.0 || >=22.12.0`. Use a supported Node version satisfying those engines, for example Node 22.12 or newer in its supported range. Verify the actual selected dependency versions when implementing an optional frontend.

Sources: [tagged install command](https://github.com/goravel/inertia/blob/v1.18.0/console/install_command.go), [Vue manifest](https://github.com/goravel/inertia/blob/v1.18.0/console/stubs/vue/package.json.stub), [Vue plugin engine declaration](https://github.com/vitejs/vite-plugin-vue/blob/plugin-vue@6.0.0/packages/plugin-vue/package.json).

No Inertia frontend, SSR service or browser E2E is claimed by this first core workbench. Add and verify that surface when a package needs it.
