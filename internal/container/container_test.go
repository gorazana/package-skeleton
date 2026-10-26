package container

import (
	"errors"
	"strings"
	"testing"

	"github.com/goravel/framework/contracts/foundation"
	packagecontracts "github.com/gorazana/package-skeleton/contracts"
	"github.com/gorazana/package-skeleton/internal/testsupport"
)

type valueService struct{}

func (valueService) Greet(string) (string, error) { return "marker", nil }

type pointerService struct{}

func (*pointerService) Greet(string) (string, error) { return "marker", nil }

type functionService func()

func (functionService) Greet(string) (string, error) { return "marker", nil }

type mapService map[string]string

func (mapService) Greet(string) (string, error) { return "marker", nil }

type sliceService []string

func (sliceService) Greet(string) (string, error) { return "marker", nil }

type channelService chan string

func (channelService) Greet(string) (string, error) { return "marker", nil }

func TestResolveRejectsNilAndTypedNilApplications(t *testing.T) {
	var typedNil *missingApplication
	for _, app := range []foundation.Application{nil, typedNil} {
		if service, err := Resolve(app); err == nil || service != nil || !strings.Contains(err.Error(), "application is nil") {
			t.Fatalf("Resolve(%T) = %v, %v", app, service, err)
		}
	}
}

type missingApplication struct{ foundation.Application }

func (*missingApplication) Make(any) (any, error) { panic("typed nil application must not be called") }

func TestResolvePreservesContainerFailureAndRejectsInvalidValues(t *testing.T) {
	cause := errors.New("factory failure")
	app := testsupport.NewApplication()
	app.Singleton(Binding, func(foundation.Application) (any, error) { return nil, cause })
	if _, err := Resolve(app); !errors.Is(err, cause) {
		t.Fatalf("factory error lost: %v", err)
	}
	for _, value := range []any{"wrong", nil, (*pointerService)(nil), functionService(nil), mapService(nil), sliceService(nil), channelService(nil)} {
		app := testsupport.NewApplication()
		app.Instance(Binding, value)
		if _, err := Resolve(app); err == nil {
			t.Fatalf("accepted invalid binding %T", value)
		}
	}
}

func TestResolveAcceptsValueAndPointerImplementationsWithoutCaching(t *testing.T) {
	app := testsupport.NewApplication()
	first := &pointerService{}
	app.Instance(Binding, first)
	got, err := Resolve(app)
	if err != nil || got != first {
		t.Fatalf("pointer result: %T %v", got, err)
	}
	app.Instance(Binding, valueService{})
	app.Fresh(Binding)
	got, err = Resolve(app)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got.(valueService); !ok {
		t.Fatalf("retained old binding: %T", got)
	}
	var _ packagecontracts.Service = valueService{}
}
