package scaffold

import "testing"

func TestProfileDefaults(t *testing.T) {
 p, err := (Profile{}).Normalize()
 if err != nil { t.Fatal(err) }
 if p.Family != FamilyFramework || p.Delivery != DeliveryHybrid { t.Fatalf("unexpected default profile: %+v", p) }
 if err := p.Active(); err != nil { t.Fatal(err) }
}

func TestProfileRejectsUnknownModes(t *testing.T) {
 for _, p := range []Profile{
  {Family: "unknown", Delivery: DeliveryHybrid},
  {Family: FamilyAPI, Delivery: "unknown"},
  {Family: FamilyLibrary, Delivery: DeliveryApplicationOwned},
 } {
  if _, err := p.Normalize(); err == nil { t.Errorf("expected invalid profile: %+v", p) }
 }
}

func TestProfileDoesNotPretendUnsupportedGenerationWorks(t *testing.T) {
 for _, p := range []Profile{
  {Family: FamilyDomain, Delivery: DeliveryHybrid},
  {Family: FamilyFramework, Delivery: DeliveryEmbedded},
  {Family: FamilyDomain, Delivery: DeliveryApplicationOwned},
 } {
  normalized, err := p.Normalize()
  if err != nil { t.Fatal(err) }
  if normalized.Active() == nil { t.Errorf("unsupported profile accepted: %+v", p) }
 }
}
