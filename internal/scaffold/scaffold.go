// Package scaffold creates packages from a reviewed, explicit file manifest.
// Generation has no network, Git, or host-application side effects.
package scaffold

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"net/netip"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/mod/modfile"
)

// Options describes the new package. InPlace rewrites the source checkout.
// Otherwise Output must be a new directory outside the template source whose
// parent already exists. InPlace and Output are mutually exclusive.
type Options struct {
	SourceOwnershipSelected bool
	AllowSourceOwnership    bool
	ComponentsSelected      bool
	Components              []string
	PublishSelected         bool
	PublishGroups           []string
	Native                  []string
	Profile                 Profile
	Module                  string
	Package                 string
	Output                  string
	Description             string
	Author                  string
	WithMigrations          bool
	NoExample               bool
	DryRun                  bool
	InPlace                 bool
}

// Result describes either the generated package or a validated dry run.
// It deliberately makes no claim that dependencies or tests were executed.
type Result struct {
	AllowSourceOwnership bool          `json:"allow_source_ownership"`
	Components           []string      `json:"selected_components"`
	PublishGroups        []string      `json:"publish_groups"`
	Native               []string      `json:"native_contracts"`
	Family               PackageFamily `json:"family"`
	Delivery             DeliveryMode  `json:"delivery"`
	Module               string        `json:"module"`
	Package              string        `json:"package"`
	Output               string        `json:"output"`
	Description          string        `json:"description"`
	Author               string        `json:"author"`
	Provider             string        `json:"provider"`
	WithMigrations       bool          `json:"with_migrations"`
	WithExample          bool          `json:"with_example"`
	DryRun               bool          `json:"dry_run"`
	InPlace              bool          `json:"in_place"`
	Files                []string      `json:"files"`
	Removed              []string      `json:"removed,omitempty"`
}

type manifest struct {
	Version  int      `json:"version"`
	Source   identity `json:"source"`
	Defaults defaults `json:"defaults"`
	Entries  []entry  `json:"entries"`
	Cleanup  []string `json:"cleanup,omitempty"`
}
type identity struct {
	Module   string `json:"module"`
	Package  string `json:"package"`
	Provider string `json:"provider"`
}
type defaults struct {
	Description string `json:"description"`
	Author      string `json:"author"`
}
type entry struct {
	Source   string `json:"source"`
	Target   string `json:"target,omitempty"`
	Optional bool   `json:"optional,omitempty"`
}
type file struct {
	name       string
	source     string
	sourceInfo fs.FileInfo
	data       []byte
	mode       fs.FileMode
}

var packageName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
var identityToken = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)

// External URLs and import-like paths are not package-identity tokens. The
// template's full module is replaced separately, before this protection.
var reference = regexp.MustCompile("(?:https?://|ssh://|git@|[A-Za-z0-9.-]+\\.[A-Za-z]{2,}/)[^\\s\"'<>`\\[\\]{}()]+")

// Generate validates metadata and every selected file before making any writes.
// It stages the complete result, then either exclusively creates Output or
// rewrites the selected source files in place with rollback on ordinary errors.
func Generate(source string, options Options) (Result, error) {
	profile, profileErr := options.Profile.Normalize()
	if profileErr != nil {
		return Result{}, profileErr
	}
	if err := profile.Active(); err != nil {
		return Result{}, err
	}
	sourceOwnership := profile.Delivery == DeliveryApplicationOwned
	if options.SourceOwnershipSelected {
		sourceOwnership = options.AllowSourceOwnership
	}
	if profile.Delivery == DeliveryApplicationOwned && !sourceOwnership {
		return Result{}, errors.New("application-owned delivery requires source ownership")
	}
	if profile.Family == FamilyLibrary && sourceOwnership {
		return Result{}, errors.New("plain Go libraries do not use the Goravel source installer")
	}
	components, componentErr := ResolveComponents(profile.Family, options.Components, options.ComponentsSelected)
	if componentErr != nil {
		return Result{}, componentErr
	}
	if options.NoExample {
		if options.ComponentsSelected && len(options.Components) > 0 {
			return Result{}, errors.New("--no-example cannot include example components; omit --components or use --components=none")
		}
		if options.WithMigrations {
			return Result{}, errors.New("--no-example cannot enable example migrations")
		}
		components = []string{}
	}
	native, nativeErr := NativeContracts(options.Native)
	if nativeErr != nil {
		return Result{}, nativeErr
	}
	if profile.Family == FamilyLibrary && len(native) > 0 {
		return Result{}, errors.New("embedded plain Go libraries cannot declare mandatory Goravel contracts")
	}
	published := append([]string(nil), publicationGroups...)
	if options.PublishSelected {
		var groupErr error
		published, groupErr = normalizePublication(options.PublishGroups)
		if groupErr != nil {
			return Result{}, groupErr
		}
		if profile.Family == FamilyLibrary && len(published) > 0 {
			return Result{}, errors.New("embedded libraries cannot publish Goravel resources")
		}
	}
	if profile.Family == FamilyLibrary {
		published = []string{}
	}
	if options.NoExample {
		kept := []string{}
		for _, group := range published {
			if group == "stubs" || group == "migrations" {
				if options.PublishSelected {
					return Result{}, fmt.Errorf("--no-example cannot publish %s; choose config,provider or none", group)
				}
				continue
			}
			kept = append(kept, group)
		}
		published = kept
	}
	selected := Result{Components: components}
	if profile.Delivery == DeliveryEmbedded {
		if options.PublishSelected && len(published) > 0 {
			return Result{}, errors.New("embedded delivery does not publish application files; use hybrid")
		}
		published = []string{}
	}
	if !hasComponent(selected, "database") {
		if options.WithMigrations {
			return Result{}, errors.New("migration registration requires the database component")
		}
		kept := []string{}
		for _, group := range published {
			if group == "migrations" {
				if options.PublishSelected {
					return Result{}, errors.New("publishing migrations requires the database component")
				}
				continue
			}
			kept = append(kept, group)
		}
		published = kept
	}

	if err := validateModule(options.Module); err != nil {
		return Result{}, err
	}
	if err := validatePackage(options.Package); err != nil {
		return Result{}, err
	}
	if options.InPlace && options.Output != "" {
		return Result{}, errors.New("in-place and output are mutually exclusive")
	}
	if !options.InPlace && options.Output == "" {
		return Result{}, errors.New("output is required")
	}
	if err := validateText("description", options.Description); err != nil {
		return Result{}, err
	}
	if err := validateText("author", options.Author); err != nil {
		return Result{}, err
	}
	source, err := filepath.Abs(source)
	if err != nil {
		return Result{}, fmt.Errorf("source path: %w", err)
	}
	if err := noSymlinks(source); err != nil {
		return Result{}, fmt.Errorf("source: %w", err)
	}
	output := source
	if !options.InPlace {
		output, err = filepath.Abs(options.Output)
		if err != nil {
			return Result{}, fmt.Errorf("output path: %w", err)
		}
		if within(source, output) {
			return Result{}, errors.New("output must be outside the source directory")
		}
		if err := validateDestination(output); err != nil {
			return Result{}, err
		}
	}
	root, err := os.OpenRoot(source)
	if err != nil {
		return Result{}, fmt.Errorf("open template source: %w", err)
	}
	defer root.Close()
	config, err := readManifest(root)
	if err != nil {
		return Result{}, err
	}
	options.Output = output
	if strings.TrimSpace(options.Description) == "" {
		options.Description = config.Defaults.Description
	}
	if strings.TrimSpace(options.Author) == "" {
		options.Author = config.Defaults.Author
	}
	if err := validateText("description", options.Description); err != nil {
		return Result{}, err
	}
	if err := validateText("author", options.Author); err != nil {
		return Result{}, err
	}
	result := Result{
		AllowSourceOwnership: sourceOwnership,
		Components:           components,
		PublishGroups:        published,
		Native:               native,
		Family:               profile.Family,
		Delivery:             profile.Delivery,
		Module:               options.Module,
		Package:              options.Package,
		Output:               output,
		Description:          strings.TrimSpace(options.Description),
		Author:               strings.TrimSpace(options.Author),
		Provider:             providerName(options.Package),
		WithMigrations:       options.WithMigrations,
		WithExample:          !options.NoExample && profile.Family != FamilyLibrary,
		DryRun:               options.DryRun,
		InPlace:              options.InPlace,
		Files:                []string{},
	}
	if profile.Family == FamilyLibrary && profile.Delivery == DeliveryEmbedded {
		result.Provider = ""
		if options.InPlace {
			return Result{}, errors.New("library/embedded generation requires --output; in-place conversion of a framework template is unsafe")
		}
		library, err := libraryFiles(root, result)
		if err != nil {
			return Result{}, err
		}
		for _, item := range library {
			result.Files = append(result.Files, item.name)
		}
		if !options.DryRun {
			if err := publish(output, library); err != nil {
				return Result{}, err
			}
		}
		return result, nil
	}
	files, err := collect(root, config, result)
	if err != nil {
		return Result{}, err
	}
	files, err = applyProfile(root, &config, files, result)
	if err != nil {
		return Result{}, err
	}
	if options.NoExample {
		files, err = applyFoundation(root, &config, files, result)
		if err != nil {
			return Result{}, err
		}
	}
	for _, f := range files {
		result.Files = append(result.Files, f.name)
	}
	if options.InPlace {
		plan, err := planInPlace(root, config, files)
		if err != nil {
			return Result{}, err
		}
		result.Removed = plan.removed
		if !options.DryRun {
			if err := publishInPlace(root, plan, files); err != nil {
				return Result{}, err
			}
		}
	} else if !options.DryRun {
		if err := publish(output, files); err != nil {
			return Result{}, err
		}
	}
	return result, nil
}

func readManifest(root *os.Root) (manifest, error) {
	var config manifest
	info, err := root.Lstat("template.json")
	if err != nil {
		return config, fmt.Errorf("read template.json: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return config, errors.New("template.json must not be a symlink")
	}
	if !info.Mode().IsRegular() {
		return config, errors.New("template.json must be a regular file")
	}
	b, err := root.ReadFile("template.json")
	if err != nil {
		return config, fmt.Errorf("read template.json: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return config, fmt.Errorf("invalid template.json: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return config, errors.New("template.json must contain one JSON object")
	}
	if config.Version != 1 {
		return config, fmt.Errorf("unsupported template manifest version %d", config.Version)
	}
	if err := validateModule(config.Source.Module); err != nil {
		return config, fmt.Errorf("template source: %w", err)
	}
	if err := validatePackage(config.Source.Package); err != nil {
		return config, fmt.Errorf("template source: %w", err)
	}
	if config.Source.Provider != providerName(config.Source.Package) {
		return config, errors.New("template provider must match the source package identity")
	}
	if len(config.Entries) == 0 {
		return config, errors.New("template manifest has no entries")
	}
	for _, e := range config.Entries {
		if err := portablePath(e.Source); err != nil {
			return config, fmt.Errorf("manifest source %q: %w", e.Source, err)
		}
		if e.Target != "" {
			if err := portablePath(e.Target); err != nil {
				return config, fmt.Errorf("manifest target %q: %w", e.Target, err)
			}
		}
	}
	for _, name := range config.Cleanup {
		if err := validateCleanup(name); err != nil {
			return config, fmt.Errorf("manifest cleanup %q: %w", name, err)
		}
	}
	return config, nil
}

func collect(root *os.Root, config manifest, result Result) ([]file, error) {
	// A nil selection is the historical default; a non-nil empty slice means
	// publishing was explicitly disabled. Generate always supplies a selection.
	if result.PublishGroups == nil {
		result.PublishGroups = append([]string(nil), publicationGroups...)
	}
	files := []file{}
	seen := map[string]bool{}
	metadataFound := false
	for _, e := range config.Entries {
		sourceInfo, err := inspectSource(root, e.Source)
		if err != nil {
			if e.Optional && errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("manifest source %q: %w", e.Source, err)
		}
		if sourceInfo.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("symlink in template source: %s", e.Source)
		}
		target := e.Target
		if target == "" {
			target = e.Source
		}
		err = fs.WalkDir(root.FS(), e.Source, func(name string, item fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if excluded(name) {
				if item.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if item.Type()&fs.ModeSymlink != 0 {
				return fmt.Errorf("symlink in template source: %s", name)
			}
			if item.IsDir() {
				return nil
			}
			info, err := item.Info()
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("non-regular template file: %s", name)
			}
			destination := target
			if sourceInfo.IsDir() {
				suffix := strings.TrimPrefix(name, e.Source+"/")
				destination = path.Join(target, suffix)
			}
			destination = renameIdentity(destination, config.Source.Package, result.Package)
			if err := portablePath(destination); err != nil {
				return fmt.Errorf("generated path %q: %w", destination, err)
			}
			if excluded(destination) {
				return fmt.Errorf("manifest target is excluded: %s", destination)
			}
			key := strings.ToLower(destination)
			if seen[key] {
				return fmt.Errorf("duplicate generated destination: %s", destination)
			}
			// A file cannot also be the parent of another generated file.
			for previous := range seen {
				if strings.HasPrefix(previous, key+"/") || strings.HasPrefix(key, previous+"/") {
					return fmt.Errorf("conflicting generated destination: %s", destination)
				}
			}
			seen[key] = true
			data, err := root.ReadFile(filepath.FromSlash(name))
			if err != nil {
				return fmt.Errorf("read %s: %w", name, err)
			}
			if utf8.Valid(data) && !bytes.ContainsRune(data, 0) {
				text := transform(string(data), config.Source, result)
				data = []byte(text)
			}
			if destination == "package.gorazana.json" {
				var declaration map[string]any
				if err := json.Unmarshal(data, &declaration); err != nil {
					return fmt.Errorf("package declaration: %w", err)
				}
				declaration["capabilities"] = result.Native
				declaration["publish_groups"] = result.PublishGroups
				data, err = json.MarshalIndent(declaration, "", "  ")
				if err != nil {
					return err
				}
				data = append(data, '\n')
			}
			if path.Base(destination) == "go.mod" {
				data = []byte(fixLocalRequirement(string(data), result.Module))
				module, parseErr := modfile.Parse(destination, data, nil)
				if parseErr != nil {
					return fmt.Errorf("generated module %s: %w", destination, parseErr)
				}
				module.SortBlocks()
				module.Cleanup()
				data, err = module.Format()
				if err != nil {
					return err
				}
			}
			if destination == "internal/metadata/metadata.go" {
				data, err = setMigrations(data, result.WithMigrations)
				if err != nil {
					return err
				}
				data, err = setPublication(data, result.PublishGroups)
				if err != nil {
					return err
				}
				metadataFound = true
			}
			if strings.HasSuffix(destination, ".go") {
				data, err = format.Source(data)
				if err != nil {
					return fmt.Errorf("generated Go file %s is invalid: %w", destination, err)
				}
			}
			files = append(files, file{name: destination, source: name, sourceInfo: info, data: data, mode: 0644 | (info.Mode().Perm() & 0111)})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if !metadataFound {
		return nil, errors.New("template must include internal/metadata/metadata.go")
	}
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	return files, nil
}

func transform(text string, source identity, result Result) string {
	// Splitting before identity substitution protects the entire newly supplied
	// module, even when it itself contains the source word (e.g. skeleton-tools).
	pieces := strings.Split(text, source.Module)
	for i, piece := range pieces {
		var out strings.Builder
		previous := 0
		for _, location := range reference.FindAllStringIndex(piece, -1) {
			out.WriteString(renameIdentity(piece[previous:location[0]], source.Package, result.Package))
			link := piece[location[0]:location[1]]
			parsed, parseErr := url.Parse(link)
			if parseErr == nil {
				address, addressErr := netip.ParseAddr(parsed.Hostname())
				if strings.EqualFold(parsed.Hostname(), "localhost") || (addressErr == nil && address.IsLoopback()) {
					link = renameIdentity(link, source.Package, result.Package)
				}
			}
			out.WriteString(link)
			previous = location[1]
		}
		out.WriteString(renameIdentity(piece[previous:], source.Package, result.Package))
		pieces[i] = out.String()
	}
	text = strings.Join(pieces, result.Module)
	return strings.NewReplacer("{{REPOSITORY}}", RepositoryName(result.Module), "{{MODULE}}", result.Module, "{{PACKAGE}}", result.Package, "{{PROVIDER}}", result.Provider, "{{DESCRIPTION}}", result.Description, "{{AUTHOR}}", result.Author, "{{MIGRATIONS}}", strconv.FormatBool(result.WithMigrations), "{{FAMILY}}", string(result.Family), "{{DELIVERY}}", string(result.Delivery)).Replace(text)
}

// RepositoryName derives a display name from a module path. A GitHub repository
// may itself be named v2; a version suffix must come after its owner and name.
func RepositoryName(module string) string {
	repository := path.Base(module)
	if strings.HasPrefix(module, "github.com/") && len(strings.Split(module, "/")) == 3 {
		return repository
	}
	if strings.HasPrefix(repository, "v") {
		if major, err := strconv.ParseUint(repository[1:], 10, 64); err == nil && major >= 2 {
			return path.Base(path.Dir(module))
		}
	}
	return repository
}

func renameIdentity(text, oldName, newName string) string {
	oldUpper, newUpper := strings.ToUpper(oldName), strings.ToUpper(newName)
	oldExported, newExported := exported(oldName), exported(newName)
	return identityToken.ReplaceAllStringFunc(text, func(word string) string {
		// Published providers share the host's providers namespace. Do not fold
		// away underscores: parcel and parcel_ must produce distinct Go types.
		if word == providerName(oldName) {
			return providerName(newName)
		}
		// Underscores separate identity tokens in filenames and environment keys.
		parts := strings.Split(word, "_")
		for i, part := range parts {
			switch part {
			case oldName:
				parts[i] = newName
			case oldUpper:
				parts[i] = newUpper
			default:
				parts[i] = strings.ReplaceAll(part, oldExported, newExported)
				if strings.HasPrefix(parts[i], oldName) && len(parts[i]) > len(oldName) {
					next := parts[i][len(oldName)]
					if next >= 'A' && next <= 'Z' {
						parts[i] = newName + parts[i][len(oldName):]
					}
				}
			}
		}
		return strings.Join(parts, "_")
	})
}

func setMigrations(data []byte, enabled bool) ([]byte, error) {
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, "internal/metadata/metadata.go", data, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("invalid package metadata: %w", err)
	}
	count := 0
	ast.Inspect(parsed, func(node ast.Node) bool {
		value, ok := node.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, name := range value.Names {
			if name.Name == "WithMigrations" {
				if len(value.Values) != len(value.Names) {
					return false
				}
				value.Values[i] = ast.NewIdent(strconv.FormatBool(enabled))
				count++
			}
		}
		return true
	})
	if count != 1 {
		return nil, errors.New("metadata must define exactly one WithMigrations value")
	}
	var output bytes.Buffer
	if err := format.Node(&output, fset, parsed); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func publish(output string, files []file) error { return publishWithFaults(output, files, nil) }

// publishWithFaults is publish with an optional crash-consistency test hook
// that fails a named step as if the operating system had refused it.
func publishWithFaults(output string, files []file, fault func(step string) error) error {
	step := func(name string) error {
		if fault == nil {
			return nil
		}
		return fault(name)
	}
	parent, base := filepath.Dir(output), filepath.Base(output)
	// Recheck immediately before writes: dry-run and validation created nothing.
	if err := validateDestination(output); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, "."+base+"-stage-")
	if err != nil {
		return fmt.Errorf("create staging directory: %w", err)
	}
	defer os.RemoveAll(stage)
	stageRoot, err := os.OpenRoot(stage)
	if err != nil {
		return err
	}
	for _, f := range files {
		name := filepath.FromSlash(f.name)
		if err := stageRoot.MkdirAll(filepath.Dir(name), 0755); err != nil {
			stageRoot.Close()
			return err
		}
		if err := step("stage " + f.name); err != nil {
			stageRoot.Close()
			return err
		}
		handle, err := stageRoot.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, f.mode)
		if err != nil {
			stageRoot.Close()
			return err
		}
		_, writeErr := handle.Write(f.data)
		closeErr := handle.Close()
		if err := errors.Join(writeErr, closeErr); err != nil {
			stageRoot.Close()
			return err
		}
	}
	if err := stageRoot.Close(); err != nil {
		return err
	}
	parentRoot, err := os.OpenRoot(parent)
	if err != nil {
		return err
	}
	defer parentRoot.Close()
	// Mkdir is the exclusive claim; unlike Rename it cannot replace an existing
	// empty directory. Moving staged entries afterwards also works on Windows.
	if err := step("create output"); err != nil {
		return fmt.Errorf("create new output (existing destinations are refused): %w", err)
	}
	if err := parentRoot.Mkdir(base, 0755); err != nil {
		return fmt.Errorf("create new output (existing destinations are refused): %w", err)
	}
	owned, err := parentRoot.Lstat(base)
	if err != nil {
		return err
	}
	complete := false
	defer func() {
		if !complete {
			current, e := parentRoot.Lstat(base)
			if e == nil && os.SameFile(owned, current) {
				_ = parentRoot.RemoveAll(base)
			}
		}
	}()
	entries, err := os.ReadDir(stage)
	if err != nil {
		return err
	}
	for _, e := range entries {
		current, err := parentRoot.Lstat(base)
		if err != nil || !os.SameFile(owned, current) {
			return errors.New("output directory changed during generation")
		}
		if err := step("move " + e.Name()); err != nil {
			return fmt.Errorf("publish generated files: %w", err)
		}
		if err := parentRoot.Rename(filepath.Join(filepath.Base(stage), e.Name()), filepath.Join(base, e.Name())); err != nil {
			return fmt.Errorf("publish generated files: %w", err)
		}
	}
	complete = true
	return nil
}

func validateDestination(output string) error {
	if _, err := os.Lstat(output); err == nil {
		return errors.New("output already exists; choose a new directory")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("output path: %w", err)
	}
	parent := filepath.Dir(output)
	if err := noSymlinks(parent); err != nil {
		return fmt.Errorf("output parent: %w", err)
	}
	info, err := os.Stat(parent)
	if err != nil {
		return fmt.Errorf("output parent must already exist: %w", err)
	}
	if !info.IsDir() {
		return errors.New("output parent must be a directory")
	}
	return nil
}

// Check every ancestor of a manifest entry, not only its final component.
// os.Root confines reads, but intentionally permits links that stay within its
// root; template selection has the stronger rule that no symlinks are accepted.
func inspectSource(root *os.Root, name string) (fs.FileInfo, error) {
	var info fs.FileInfo
	var err error
	components := strings.Split(name, "/")
	for i := range components {
		component := filepath.FromSlash(strings.Join(components[:i+1], "/"))
		info, err = root.Lstat(component)
		if err != nil {
			return nil, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("symlink in template source: %s", component)
		}
	}
	return info, nil
}

func noSymlinks(name string) error {
	name = filepath.Clean(name)
	for {
		info, err := os.Lstat(name)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink is not permitted: %s", name)
		}
		parent := filepath.Dir(name)
		if parent == name {
			break
		}
		name = parent
	}
	return nil
}

func within(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	return err == nil && (rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))))
}

func validateText(name, value string) error {
	if !utf8.ValidString(value) {
		return fmt.Errorf("%s must be valid UTF-8", name)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return fmt.Errorf("%s must be a single line without control characters", name)
		}
	}
	return nil
}

func validatePackage(name string) error {
	if !packageName.MatchString(name) {
		return errors.New("package must be a lowercase ASCII Go identifier beginning with a letter")
	}
	if token.Lookup(name).IsKeyword() || types.Universe.Lookup(name) != nil {
		return fmt.Errorf("package %q is reserved by Go", name)
	}
	switch name {
	case "main", "config", "providers", "migrations", "contracts", "commands", "console", "resources", "installation", "metadata", "foundation", "schema", "database", "log", "route", "validation", "view", "gin", "sqlite", "facades", "stdhttp", "testing", "fmt", "errors", "os", "strings", "bytes", "path", "filepath", "io", "fs", "context", "sync", "time", "runtime", "http", "json", "reflect", "strconv", "embed":
		return fmt.Errorf("package %q is reserved for generated imports", name)
	}
	return nil
}

func validateModule(module string) error {
	if module == "" {
		return errors.New("module is required")
	}
	if !utf8.ValidString(module) {
		return errors.New("module must be valid UTF-8")
	}
	parts := strings.Split(module, "/")
	first := parts[0]
	if !strings.Contains(first, ".") || strings.HasPrefix(first, "-") {
		return errors.New("module must begin with a lowercase domain, without a URL scheme")
	}
	for _, r := range first {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '-') {
			return fmt.Errorf("invalid module domain %q", first)
		}
	}
	for _, part := range parts {
		if part == "" || strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".") {
			return fmt.Errorf("invalid module path element %q", part)
		}
		for _, r := range part {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-._~", r)) {
				return fmt.Errorf("invalid character in module path %q", part)
			}
		}
		short := strings.SplitN(part, ".", 2)[0]
		if windowsReserved(short) {
			return fmt.Errorf("module path element %q is reserved on Windows", part)
		}
		if i := strings.LastIndexByte(short, '~'); i >= 0 && i < len(short)-1 {
			if _, err := strconv.ParseUint(short[i+1:], 10, 64); err == nil {
				return fmt.Errorf("module path element %q resembles a Windows short name", part)
			}
		}
	}
	last := parts[len(parts)-1]
	if len(last) > 1 && last[0] == 'v' {
		suffix := last[1:]
		if strings.IndexFunc(suffix, func(r rune) bool { return (r < '0' || r > '9') && r != '.' }) < 0 {
			major, err := strconv.ParseUint(suffix, 10, 64)
			if err != nil || major < 2 || suffix[0] == '0' {
				return errors.New("module major version suffix must be /v2 or higher without leading zeroes")
			}
		}
	}
	return nil
}

// A generated v2+ module needs the matching major in the workbench's local
// require directive even though the module is replaced by the parent directory.
func fixLocalRequirement(text, module string) string {
	last := path.Base(module)
	if len(last) < 2 || last[0] != 'v' {
		return text
	}
	major, err := strconv.ParseUint(last[1:], 10, 64)
	if err != nil || major < 2 {
		return text
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == "require" {
			fields = fields[1:]
		}
		if len(fields) >= 2 && fields[0] == module && fields[1] == "v0.0.0" {
			lines[i] = strings.Replace(line, "v0.0.0", last+".0.0", 1)
		}
	}
	return strings.Join(lines, "\n")
}

func portablePath(name string) error {
	if name == "." || !fs.ValidPath(name) || strings.ContainsAny(name, "\\:\x00") {
		return errors.New("must be a relative slash-separated path without traversal")
	}
	for _, part := range strings.Split(name, "/") {
		if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") || windowsReserved(strings.SplitN(part, ".", 2)[0]) {
			return errors.New("path is not portable across supported operating systems")
		}
	}
	return nil
}

func windowsReserved(name string) bool {
	name = strings.ToUpper(name)
	switch name {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	return len(name) == 4 && (strings.HasPrefix(name, "COM") || strings.HasPrefix(name, "LPT")) && name[3] >= '1' && name[3] <= '9'
}

func exported(name string) string {
	parts := strings.Split(name, "_")
	for i, part := range parts {
		if part != "" {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, "")
}

// FacadeName is the generated convenience function, independent of the provider
// type published into the consuming application's shared providers namespace.
func FacadeName(packageName string) string {
	return exported(packageName)
}

func providerName(name string) string {
	return strings.ToUpper(name[:1]) + name[1:] + "ServiceProvider"
}

func excluded(name string) bool {
	// Exclude generated coverage evidence, but retain the source toolkit in scripts/coverage.
	if name == "coverage" || strings.HasPrefix(name, "coverage/") {
		return true
	}
	for _, part := range strings.Split(name, "/") {
		switch part {
		case ".git", ".hg", ".svn", ".superpowers", ".cache", ".gocache", ".gomodcache", "node_modules", "vendor", "build", "dist", ".DS_Store", "__pycache__", ".gorazana":
			return true
		}
	}
	for _, prefix := range []string{"cmd/configure", "internal/scaffold", "tests/generation", "docs/superpowers", "workbench/storage/logs", "workbench/storage/framework/cache", "workbench/storage/framework/sessions", "workbench/storage/framework/views"} {
		if name == prefix || strings.HasPrefix(name, prefix+"/") {
			return true
		}
	}
	switch name {
	case "template.json", "docs/RESEARCH.md", "docs/IMPLEMENTATION_STATUS.md":
		return true
	}
	if strings.HasPrefix(name, "workbench/") {
		base := path.Base(name)
		if base == ".env" || (strings.HasPrefix(base, ".env.") && base != ".env.example") || strings.HasSuffix(base, ".log") {
			return true
		}
		// SQLite may leave runtime sidecars beside a database while it is open.
		for _, suffix := range []string{"-wal", "-shm", "-journal"} {
			base = strings.TrimSuffix(base, suffix)
		}
		if strings.HasSuffix(base, ".sqlite") || strings.HasSuffix(base, ".sqlite3") || strings.HasSuffix(base, ".db") {
			return true
		}
	}
	return false
}
