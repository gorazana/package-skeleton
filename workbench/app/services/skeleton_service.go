package services

import "github.com/gorazana/package-skeleton/workbench/app/facades"

const SkeletonBinding = "workbench.skeleton"

// SkeletonService is the application's greeting use case. It resolves through
// the local facade for each call, so a refreshed host binding takes effect even
// when the application service and its controller have already been created.
type SkeletonService struct{}

func (*SkeletonService) Greet(name string) (string, error) {
	return facades.Skeleton().Greet(name)
}
