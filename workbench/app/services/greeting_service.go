package services

import "github.com/elcomware/goravel-package-skeleton/workbench/app/facades"

const GreetingBinding = "workbench.greeting"

// GreetingService is the application's greeting use case. It resolves through
// the local facade for each call, so a refreshed host binding takes effect even
// when the application service and its controller have already been created.
type GreetingService struct{}

func (*GreetingService) Greet(name string) (string, error) {
	return facades.Skeleton().Greet(name)
}
