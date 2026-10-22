# Frontends for a Goravel package

A package can deliver a documentation page, an administration screen, or reusable UI without becoming a second Goravel application. Keep its backend implementation in the package's `core/`, configuration in `config/`, route registration in `routes/`, and UI resources in `resources/`. The workbench remains the consuming application that registers and exercises those features.

Choose the rendering approach that fits the package. The native-view, `templ`, and Inertia sections below are extension recipes. The core workbench exercises backend APIs; these recipes do not add a frontend, an asset publication group, JavaScript dependencies, or browser coverage to the skeleton.

| Approach | Useful for | Customization contract | Additional build work |
| --- | --- | --- | --- |
| Goravel views with `html/template` | Documentation, forms, and small server-rendered screens | Application `.tmpl` views override matching package defaults | Deploy template files; reload the template engine after edits |
| `templ` | Typed Go components and reusable server-rendered UI | Application supplies a component factory or renderer through a Go contract | Generate Go code from `.templ`, then rebuild |
| `goravel/inertia` | Vue or React pages using the application's sessions and server routes | Application page resolver selects local pages before package pages | Install compatible Go/Node dependencies and build the host frontend |

Goravel 1.18 supports package view directories. `templ` compiles components into Go functions. Inertia resolves server-supplied page names in the JavaScript application. These mechanisms require different override designs. Sources: [Goravel views](https://www.goravel.dev/the-basics/views.html), [templ components](https://templ.guide/core-concepts/components/), [Inertia client setup](https://inertiajs.com/docs/v3/installation/client-side-setup).

## Source ownership and resource layout

Use the package name as a prefix for view names, browser assets, page identifiers, route names, and publication tags. The following optional layout uses `example` as a placeholder; it is a design guide, not a list of generated features.

| Package path | Responsibility | Possible consuming application location |
| --- | --- | --- |
| `core/http/controllers/`, `core/http/middleware/` | Package HTTP behavior | Imported from the Go module; keep host-specific authentication wiring in the application |
| `routes/` | Package route registration | Called by the provider or host's route setup, with explicit enablement and prefix |
| `resources/views/example/` | Native `.tmpl` defaults | `resources/views/example/` for editable overrides |
| `resources/templ/` | Optional `.templ` components and generated `*_templ.go` | Imported as Go code; application replacement components live in the host module |
| `resources/frontend/` | Optional frontend source, package manifest, and build configuration | A published directory such as `resources/js/vendor/example/`, or an explicitly imported npm package |
| `resources/assets/` | Distributable CSS, scripts, fonts, images, or a complete built asset tree | `public/vendor/example/` |
| `resources/stubs/` | Templates used by package generators | `stubs/example/` for application overrides |
| `config/` and the provider publication stub | Package defaults and source templates for host configuration/providers | The host's configured `config/` and provider paths |

Keep source files and generated browser assets distinct. A package release should say whether it distributes a ready-to-serve build, frontend source for the application to compile, or both. Publishing TypeScript or a Vue component into `public/` does not build it. Publishing a Go provider or `templ` component does not load it into a running binary.

The workbench may use local module replacement and local JavaScript imports while developing. Add an installation check using the actual released distribution mechanism before promising that consumers can install the UI.

## Option 1: native Goravel views

### Registration and template names

Goravel's view API accepts a filesystem directory with `LoadViewsFrom(path)`. It does not take a Laravel-style namespace parameter. Register a real deployed directory before the HTTP driver's template engine is initialized:

```go
// Inside the package provider, after obtaining an absolute deployed directory:
app.MakeView().LoadViewsFrom(defaultViewsDirectory)
```

For a file at `resources/views/example/index.tmpl`, use a matching explicit name:

```gotemplate
{{ define "example/index.tmpl" }}
<!doctype html>
<html lang="en">
  <head><meta charset="utf-8"><title>{{ .title }}</title></head>
  <body><h1>{{ .title }}</h1></body>
</html>
{{ end }}
```

Render it with `ctx.Response().View().Make("example/index.tmpl", data)`. Keep one named template per file and prefix partial names too. Gin 1.18 identifies a file's first `define` when resolving package collisions. An unrelated name such as `header` can collide with another package even when its file sits inside a different directory. Sources: [view contract](https://github.com/goravel/framework/blob/v1.18.0/contracts/view/view.go), [Gin template loader](https://github.com/goravel/gin/blob/v1.18.0/template.go).

### Override precedence and deployment

With the standard Gin template loader, application views take precedence over package views with matching definitions; the first registered package directory wins between package defaults. Publish an override to the same application-relative path and keep its `define` name unchanged. `View().Exists` checks application paths and registered package paths, while `View().First` allows an explicitly ordered list of alternate view names. Sources: [Goravel views](https://www.goravel.dev/the-basics/views.html), [framework view implementation](https://github.com/goravel/framework/blob/v1.18.0/view/view.go).

The published file becomes application-owned. Preserve edits on subsequent publishes unless the user selects `--force`; explain when an upstream template change requires a manual merge. Gin builds its template set when the route engine is initialized, so publishing a view is not a hot-reload guarantee. Restart or rebuild the host as appropriate. A custom template engine must implement and test its own fallback behavior. Source: [Gin route initialization](https://github.com/goravel/gin/blob/v1.18.0/route.go).

`LoadViewsFrom` requires files available at runtime. The Go module cache, the package source checkout, and a path obtained with `runtime.Caller` are not dependable deployment locations. Choose and document one delivery strategy:

- Publish the required views into the application and include them in its deployment artifact.
- Deploy a separate directory of package defaults and register that directory, with application views retained as overrides.
- Embed defaults and implement an explicit extraction step or a renderer that reads an `fs.FS`. `LoadViewsFrom` itself does not accept an embedded filesystem.

For a view-enabled package, add the View dependency to its provider relationship and ensure the consuming application has the corresponding provider and compatible HTTP driver. Registering a dependency relationship does not install a missing driver. Avoid resolving the route engine before registering the package view directory.

## Option 2: compiled `templ` components

Keep `.templ` sources and generated `*_templ.go` files together in an importable Go package, for example `resources/templ/`. Pin the generator/runtime version and generate production code before building. For a reusable Go module, include the generated Go files in the release so consumers do not unexpectedly need a generator just to compile the dependency. Source: [templ generation](https://templ.guide/core-concepts/template-generation/).

A component implements `Render(context.Context, io.Writer) error`. A Goravel adapter can render into a buffer with the request context and then return `ctx.Response().Data(200, "text/html; charset=utf-8", body)`. Buffering lets the adapter handle a rendering error before sending a partial success response. Use the host's error handling for failures. Sources: [templ component contract](https://templ.guide/core-concepts/components/), [Goravel response contract](https://github.com/goravel/framework/blob/v1.18.0/contracts/http/response.go).

Expose a small package-specific renderer contract or a component factory that receives a typed page model. Bind the package implementation by default, then let the application's provider select an alternative implementation. This is an extension point to implement when adding `templ`; it is not an existing skeleton API.

Copying a `.templ` file into the application does not replace a function already compiled into the dependency. To customize it, the application must generate its own component, wire that component into the renderer/factory hook, and rebuild. When the host only needs to change content or styling, expose typed page data, layout slots, or a CSS entry point instead of requiring a full component replacement.

## Option 3: Inertia pages

Use Inertia when the package's UI belongs in an application that intentionally runs Vue or React. Keep its adapter dependency and higher toolchain floor in an optional integration module/profile, or explicitly raise the package's supported baseline. See [INERTIA.md](INERTIA.md) for the exact version distinctions and installation boundaries.

The Go package supplies page names and props; the host's frontend supplies the JavaScript resolver, client entry point, root HTML document, and build. A page name such as `Example/Documentation` should resolve through a documented host override first, then a package default. Neither Goravel view registration nor publishing files creates that JavaScript mapping automatically.

Choose whether the host compiles published frontend source or imports a separately versioned npm package. Document its peer dependencies, exported pages/components, CSS imports, and resolver hook. For SSR, use the same page selection in both browser and server builds. Source: [Inertia manual setup](https://inertiajs.com/docs/v3/installation/client-side-setup).

## Publishing assets and editable resources

Register resource groups through native `app.Publishes` and document their destinations. For example, a package adding a native view could register:

```go
app.Publishes("github.com/acme/goravel-example", map[string]string{
    "resources/views/example/index.tmpl": app.ResourcePath("views", "example", "index.tmpl"),
}, "example-views")
```

Use the host's configured path helpers instead of assuming its directory names. Add each new group to the package publisher's allowlist, verification, and tests as well as the native mappings. See [PUBLISHING.md](PUBLISHING.md) for the groups actually implemented by this skeleton. Source: [Goravel resource publication](https://www.goravel.dev/digging-deeper/package-development.html).

Use separate contracts for each resource type:

| Resource | Selection after publication | Update behavior |
| --- | --- | --- |
| Editable native view or generator stub | Application file first, bundled fallback when the implemented loader supports it | Preserve application edits by default; upstream changes may need merging |
| Go configuration/provider | Compiled application configuration or registered provider | Synchronize source registration and rebuild |
| `templ` source | Explicitly selected generated component | Regenerate, wire the replacement, and rebuild |
| Frontend source | Host bundler and Inertia resolver | Rebuild JavaScript after changes |
| Built browser assets | URLs referenced by the deployed HTML/manifest | Deploy a consistent build; users customize source, not hashed outputs |

For an independent asset bundle, reserve a URL and filesystem prefix such as `/vendor/example/` and `public/vendor/example/`. Configure the build's public base, output directory, manifest lookup, and static serving to agree. Ship the complete manifest and all referenced chunks, CSS, fonts, and images together. Avoid replacing the application's own `public/build` tree with a package-only build. Vite's manifest describes output filenames and their dependencies; copying only the entry script is insufficient. Source: [Vite backend integration](https://vite.dev/guide/backend-integration).

For Inertia pages compiled as part of the host frontend, use the host's build and manifest. Its single application bootstrap must import the package page code. A second independent bundle needs explicit integration; placing it under a public URL does not register its components in the host resolver.

## Where to add an optional profile

Extend the package implementation, then demonstrate it in the consuming workbench:

| Extension point | Change when adding a frontend |
| --- | --- |
| `core/providers/` | Declare required framework facilities; register the renderer/view resources at the right lifecycle stage |
| `config/options.go` and the published configuration stub | Add validated UI enablement, route, view, and asset settings with explicit defaults |
| `routes/web.go` and `core/http/` | Register opt-in page routes and apply the host's required middleware |
| `internal/installation/installation.go` | Extend `Host.Groups()` with the resource destinations actually supported |
| `core/console/commands/` | Extend the publisher's tag selection and output verification for those groups |
| `resources/embed.go` | Add runtime defaults only when the corresponding loader supports them; embedding alone does not register a view or asset |
| `workbench/` | Configure the consuming application, chosen frontend dependencies, and integration checks |

## Verify the surface you ship

Add checks that match the selected approach:

- **Backend:** route enablement/prefix, middleware and authorization, page data, error responses, and actual HTML or Inertia response behavior in the workbench.
- **Overrides and publication:** install a package default, publish and edit an application resource, verify the edited result is selected, then verify a repeated publish preserves it.
- **Compiled templates:** regenerate with the pinned tool, check generated output, compile the consuming module, and exercise the replacement renderer.
- **Frontend build:** install from a lockfile, run the selected type checks/build, and verify production URLs with the development server stopped.
- **Browser behavior:** add a separate opt-in browser suite for page rendering, navigation/forms, console errors, asset loading, and a host page override; include hydration if SSR is enabled.

Go tests can verify HTTP responses and publication contracts. They do not execute Vue/React, verify browser navigation, or establish that a frontend build works. Keep frontend and browser results separate in release notes and CI, and claim coverage only for the profiles actually run.
