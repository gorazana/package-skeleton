# Development tools

This separate Go module pins [Air](https://github.com/air-verse/air) for the workbench's `serve` command. The helper prepares the tool automatically, using Go's download and build caches. No global installation or PATH configuration is needed.

Air stays outside the package and application's runtime dependencies. Version 1.67.1 supports the repository's Go 1.25 floor; newer releases must be checked against that floor before updating. Air runs as a separate development executable under its upstream GPL-3.0 license.

Edit `../.air.toml` to change the watched files or build command, then restart `serve` to load those settings. The parent package and workbench are watched together; runtime output is excluded. Keep frontend compilers such as Vite or templ in their own application-specific development workflow.
