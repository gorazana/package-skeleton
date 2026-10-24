package scaffold

import (
	"fmt"
	"strings"
)

// PackageFamily describes the primary integration shape of a generated package.
// Each family has an executable generation preset and consumer fixtures.
type PackageFamily string

const (
	FamilyLibrary   PackageFamily = "library"
	FamilyFramework PackageFamily = "framework"
	FamilyAPI       PackageFamily = "api"
	FamilyAdmin     PackageFamily = "admin"
	FamilyDomain    PackageFamily = "domain"
	FamilyAdapter   PackageFamily = "adapter"
	FamilyTool      PackageFamily = "tool"
)

// DeliveryMode specifies who owns the installed implementation.
type DeliveryMode string

const (
	DeliveryEmbedded         DeliveryMode = "embedded"
	DeliveryHybrid           DeliveryMode = "hybrid"
	DeliveryApplicationOwned DeliveryMode = "application-owned"
)

// Profile is a validated description of requested generation semantics.
// Framework families support managed, hybrid and application-owned installation;
// independent Go libraries intentionally use embedded delivery only.
type Profile struct {
	Family   PackageFamily
	Delivery DeliveryMode
}

func (p Profile) Normalize() (Profile, error) {
	if p.Family == "" {
		p.Family = FamilyFramework
	}
	if p.Delivery == "" {
		p.Delivery = DeliveryHybrid
		if p.Family == FamilyLibrary {
			p.Delivery = DeliveryEmbedded
		}
	}
	switch p.Family {
	case FamilyLibrary, FamilyFramework, FamilyAPI, FamilyAdmin, FamilyDomain, FamilyAdapter, FamilyTool:
	default:
		return Profile{}, fmt.Errorf("unsupported package family %q (choose library, framework, api, admin, domain, adapter, or tool)", p.Family)
	}
	switch p.Delivery {
	case DeliveryEmbedded, DeliveryHybrid, DeliveryApplicationOwned:
	default:
		return Profile{}, fmt.Errorf("unsupported delivery mode %q (choose embedded, hybrid, or application-owned)", p.Delivery)
	}
	if p.Family == FamilyLibrary && p.Delivery == DeliveryApplicationOwned {
		return Profile{}, fmt.Errorf("library family does not support application-owned delivery")
	}
	return p, nil
}

// Active returns whether a profile is actually implemented by the current
// template. Never present design metadata as successful source generation.
func (p Profile) Active() error {
	if p.Family == FamilyLibrary && p.Delivery != DeliveryEmbedded {
		return fmt.Errorf("plain Go libraries use embedded delivery")
	}
	return nil
}

func (p Profile) String() string {
	return strings.Join([]string{string(p.Family), string(p.Delivery)}, "/")
}
