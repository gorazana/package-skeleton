package feature_test

import (
	"errors"
	"strings"
	"testing"

	contractsfoundation "github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/foundation"

	packageapi "github.com/elcomware/goravel-package-skeleton"
	"github.com/elcomware/goravel-package-skeleton/contracts"
	"github.com/elcomware/goravel-package-skeleton/facades"
)

type greeting struct{ prefix string }

func (g *greeting) Greet(name string) (string, error) { return g.prefix + name, nil }

func currentApplication(t *testing.T) *foundation.Application {
	t.Helper()
	previous := foundation.App
	app := &foundation.Application{Container: foundation.NewContainer()}
	foundation.App = app
	t.Cleanup(func() { foundation.App = previous })
	return app
}

func TestSkeletonResolvesTheCurrentApplication(t *testing.T) {
	first := currentApplication(t)
	original := &greeting{prefix: "First "}
	first.Instance(packageapi.Binding, original)
	if got := facades.Skeleton(); got != original {
		t.Fatalf("facade = %T, want the current application's binding", got)
	}

	second := &foundation.Application{Container: foundation.NewContainer()}
	replacement := &greeting{prefix: "Second "}
	second.Instance(packageapi.Binding, replacement)
	foundation.App = second
	if got := facades.Skeleton(); got != replacement {
		t.Fatal("facade retained a service from the previous application")
	}
}

func TestSkeletonHonorsRefreshedHostBinding(t *testing.T) {
	app := currentApplication(t)
	original := &greeting{prefix: "Original "}
	app.Instance(packageapi.Binding, original)
	if got := facades.Skeleton(); got != original {
		t.Fatalf("initial facade = %T, want the registered service", got)
	}

	replacement := &greeting{prefix: "Replacement "}
	app.Instance(packageapi.Binding, replacement)
	// Goravel owns the singleton cache. Rebinding an already-resolved service
	// follows its native Fresh lifecycle; the package adds no second cache.
	app.Fresh(packageapi.Binding)
	if got := facades.Skeleton(); got != replacement {
		t.Fatal("facade retained the previous service after the host refreshed its binding")
	}
	resolved, err := packageapi.Resolve(app)
	if err != nil || resolved != facades.Skeleton() {
		t.Fatalf("facade and Resolve disagree: resolved=%T, error=%v", resolved, err)
	}
}

func TestSkeletonRejectsInvalidBindings(t *testing.T) {
	for _, example := range []struct {
		name     string
		register func(*foundation.Application)
		message  string
	}{
		{name: "missing", message: packageapi.Binding},
		{name: "wrong contract", register: func(app *foundation.Application) { app.Instance(packageapi.Binding, "invalid") }, message: "must implement contracts.Service"},
		{name: "typed nil", register: func(app *foundation.Application) { app.Instance(packageapi.Binding, (*greeting)(nil)) }, message: "must implement contracts.Service"},
	} {
		t.Run(example.name, func(t *testing.T) {
			app := currentApplication(t)
			if example.register != nil {
				example.register(app)
			}
			err := panicError(t, func() { facades.Skeleton() })
			if !strings.Contains(err.Error(), example.message) {
				t.Fatalf("panic = %q, want an error containing %q", err, example.message)
			}
		})
	}
}

func TestSkeletonPreservesFactoryFailure(t *testing.T) {
	app := currentApplication(t)
	failure := errors.New("host service is unavailable")
	app.Singleton(packageapi.Binding, func(contractsfoundation.Application) (any, error) {
		return nil, failure
	})
	if err := panicError(t, func() { facades.Skeleton() }); !errors.Is(err, failure) {
		t.Fatalf("facade panic lost the factory error: %v", err)
	}
}

func TestSkeletonRequiresAFrameworkApplication(t *testing.T) {
	currentApplication(t)
	foundation.App = nil
	panicError(t, func() { facades.Skeleton() })
}

func panicError(t *testing.T, call func()) (recovered error) {
	t.Helper()
	defer func() {
		value := recover()
		var ok bool
		recovered, ok = value.(error)
		if !ok || recovered == nil {
			t.Fatalf("facade panic = %#v, want a resolution error", value)
		}
	}()
	call()
	return nil
}

var _ contracts.Service = (*greeting)(nil)
