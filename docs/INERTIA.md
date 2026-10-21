# Optional Goravel Inertia integration

Inertia is an optional frontend profile for a package that delivers application-facing Vue or React pages. The core skeleton remains on Go 1.25 and does not install Inertia, JavaScript dependencies, or an SSR service. For server-rendered alternatives and shared publication guidance, see [FRONTEND.md](FRONTEND.md).

## Compatibility and versioned APIs

Checked against official documentation and source on 21 October 2026:

| Surface | Requirement or behavior |
| --- | --- |
| Core skeleton | `go 1.25.0`, Goravel framework `v1.18.0` |
| Adapter's current default-branch README | Go 1.26+, Goravel 1.18+, Node 18+; package releases follow the framework's minor line |
| Adapter tag `v1.18.0` | `go 1.26.1`, Goravel framework `v1.18.0`, `petaki/inertia-go v1.15.0` |
| Tagged Vue frontend | Inertia client `^3.3.1`, Vite `^6.3.5`, `@vitejs/plugin-vue ^6.0.0` |
| Vue plugin 6.0.0 | Node engine `^20.19.0 || >=22.12.0` |

The README's Node 18 statement is not sufficient for that tagged Vue dependency set. Pick a supported Node release satisfying the resolved dependencies, retain a lockfile, and check the React stack's actual manifest/engines if choosing React. Adding this Go adapter to the core module raises its effective toolchain requirement; keep it in a separate integration module or explicitly upgrade the package baseline.

Sources: [current README](https://github.com/goravel/inertia/blob/master/README.md), [tagged module](https://github.com/goravel/inertia/blob/v1.18.0/go.mod), [tagged Vue manifest](https://github.com/goravel/inertia/blob/v1.18.0/console/stubs/vue/package.json.stub), [Vue plugin engine declaration](https://github.com/vitejs/vite-plugin-vue/blob/plugin-vue@6.0.0/packages/plugin-vue/package.json).

The adapter has changed its registration convention since the tag. Match code examples to the version actually installed:

| Version inspected | Root provider | Facade import |
| --- | --- | --- |
| `v1.18.0` | `goravelinertia.ServiceProvider` from `github.com/goravel/inertia` | `github.com/goravel/inertia/facades` |
| Current default branch | `inertia.ServiceProvider` | Application facade generated into `app/facades/inertia.go` by `package:install` |

The tagged setup registers the provider; it does not install that newer application facade. A reusable Go package must not import a consuming application's module path. Use the selected adapter's contract/container integration, or accept a rendering dependency from the host. Sources: [tagged setup](https://github.com/goravel/inertia/blob/v1.18.0/setup/setup.go), [tagged facade](https://github.com/goravel/inertia/blob/v1.18.0/facades/inertia.go), [current installation guide](https://github.com/goravel/inertia/blob/master/README.md).

## Install into the consuming application

Create an optional integration host with the chosen Go toolchain and adapter version. Use the adapter's native provider and installation instructions for that version. A manually pinned `v1.18.0` host, for example, uses:

```go
import goravelinertia "github.com/goravel/inertia"

// Add to the application's native provider list:
&goravelinertia.ServiceProvider{}
```

This snippet illustrates provider registration; it does not configure the frontend, sessions, or root view. Source: [tagged service provider](https://github.com/goravel/inertia/blob/v1.18.0/service_provider.go).

The adapter's `inertia:install` command is a full application scaffolder. It creates controllers, middleware, configuration, root HTML, Vue/React pages, build configuration, and `package.json`; it may replace a default web route file or write a suggested replacement beside a customized one. It also removes the default welcome view. Keep that command an explicit operation in the integration host. A reusable package installer should publish its own page resources and integration instructions without invoking the full demo scaffolder. Source: [tagged install command](https://github.com/goravel/inertia/blob/v1.18.0/console/install_command.go).

Use a dedicated web route group with `StartSession` before the Inertia request middleware, as shown in the tagged scaffold. Apply the application's required access controls before package handlers, and ensure any context needed by shared props has been established before those props are evaluated. Keep package API routes outside that group. Use request-aware shared props for user/session data; use static shared values only for data fixed at boot. Sources: [tagged web routes](https://github.com/goravel/inertia/blob/v1.18.0/console/stubs/shared/web.go.stub), [current shared-props guide](https://github.com/goravel/inertia/blob/master/README.md).

## Package pages need a host resolver

A server response naming `Example/Documentation` is a request for the host JavaScript application to resolve that component. Publishing a `.vue` or `.tsx` file, or registering a Goravel view directory, does not extend the host resolver. The adapter's tagged Vue entry point only searches `./Pages/**/*.vue`. Sources: [tagged Vue entry](https://github.com/goravel/inertia/blob/v1.18.0/console/stubs/vue/app.ts.stub), [Inertia manual client setup](https://inertiajs.com/docs/v3/installation/client-side-setup).

Choose a distribution model and state it in the package installation instructions:

- **Published source:** maintain package source under `resources/frontend/`, copy its pages into a dedicated host source directory such as `resources/js/vendor/example/Pages/`, then integrate that directory into the host build and resolver. Treat these as package defaults; put deliberate application overrides in the normal application page directory.
- **JavaScript package:** distribute an npm package exporting pages/components and required CSS, then have the host import those exports. Declare the client framework/Inertia peer dependencies and document how it tracks the Go package version.

For a Vue host using published source, the following resolver pattern checks application pages first. It is illustrative integration code, not generated or tested by this skeleton:

```ts
const applicationPages = import.meta.glob('./Pages/**/*.vue')
const examplePages = import.meta.glob('./vendor/example/Pages/**/*.vue')

async function resolvePage(name: string) {
  const applicationPage = applicationPages[`./Pages/${name}.vue`]
  if (applicationPage) return applicationPage()

  if (name.startsWith('Example/')) {
    const relative = name.slice('Example/'.length)
    const packagePage = examplePages[`./vendor/example/Pages/${relative}.vue`]
    if (packagePage) return packagePage()
  }

  throw new Error(`Unknown Inertia page: ${name}`)
}

// Integrate with the host's createInertiaApp({ resolve: resolvePage, ... }).
```

In this example, `resources/js/Pages/Example/Documentation.vue` overrides `resources/js/vendor/example/Pages/Documentation.vue`. The precedence is implemented by the resolver. Preserve application files during publication and rebuild the frontend after changing either source. Adapt the extension/import typing for React and the selected client version. If using SSR, share this resolver policy with the SSR entry point so server and browser select the same component.

## Root HTML and production assets

The adapter's root document is distinct from a native Goravel `.tmpl` view. In the tagged scaffold, `inertia.root_view` is `resources/inertia/app.gohtml`, which calls the adapter's Vite helper for its browser entry point. Keep the host's root document and application bootstrap under host control. A package normally contributes pages and components to that frontend. Source: [tagged configuration](https://github.com/goravel/inertia/blob/v1.18.0/console/stubs/shared/config_inertia.go.stub).

The tagged Vite integration defaults to `public/build`, uses `/build/` URLs, and reads `.vite/manifest.json` before the legacy `manifest.json` location. Development prefers the URL in the hot file, then the configured development URL. Production deployment must include the complete build, omit the development hot file, and leave the development URL empty. Build and deploy before starting the application: the helper caches its manifest and the provider derives the asset version during initialization. Sources: [tagged Vite configuration](https://github.com/goravel/inertia/blob/v1.18.0/console/stubs/vue/vite.config.ts.stub), [tagged Vite helper](https://github.com/goravel/inertia/blob/v1.18.0/vite.go), [tagged provider](https://github.com/goravel/inertia/blob/v1.18.0/service_provider.go).

When package pages are compiled with the host, use that host manifest. For a deliberately independent package build, reserve `public/vendor/example/` and `/vendor/example/`, then align the build output, manifest lookup, URL base, root entry, and static serving. The adapter's ordinary configuration describes one Vite build; it is not an automatic registry of package manifests. Design a separate integration if multiple independent bundles are required. See [FRONTEND.md](FRONTEND.md) for asset publication and upgrade behavior.

## Optional verification profile

Add a dedicated CI/workbench profile before advertising Inertia support:

1. Pin the adapter and supported toolchain; install JavaScript dependencies from the lockfile and build the frontend.
2. Exercise actual initial HTML and Inertia requests, session middleware, validation/redirects, and request-scoped shared props.
3. Verify the host resolver selects an application override and fails clearly for an unknown page.
4. Start the production build with the development server stopped; check referenced scripts, chunks, CSS, and images load from the intended public prefix.
5. Run a separate browser test for rendering, navigation, forms, and console errors. If supporting SSR, test hydration and the configured behavior when the SSR service is unavailable.

No Inertia frontend build, SSR service, or browser E2E result is claimed by the core skeleton's Go test suite. Add and run the relevant profile when a package adopts this integration.
