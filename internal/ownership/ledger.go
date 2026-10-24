// Package ownership plans resource publishing without modifying host files.
// Goravel's native vendor:publish performs publication; this planner prevents
// overwrites of application-owned or user-modified files.
package ownership

import (
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "fmt"
 "io/fs"
 "os"
 "path/filepath"
 "sort"
 "strings"
)

type Mode string
const (
 Embedded Mode = "embedded"
 Publishable Mode = "publishable"
 ApplicationOwned Mode = "application-owned"
 Disabled Mode = "disabled"
)
type Resource struct {
 Group string `json:"group"`
 Source string `json:"source"`
 Target string `json:"target"`
 Mode Mode `json:"mode"`
 Hash string `json:"sha256"`
}
type Ledger struct {
 Schema int `json:"schema"`
 Module string `json:"module"`
 Version string `json:"version"`
 Resources []Resource `json:"resources"`
}
type Action string
const (
 Create Action = "create"
 Preserve Action = "preserve"
 Update Action = "update"
 Conflict Action = "conflict"
 Skip Action = "skip"
 Remove Action = "remove"
)
type Decision struct {
 Resource Resource `json:"resource"`
 Action Action `json:"action"`
 Reason string `json:"reason,omitempty"`
}
func Digest(data []byte) string {
 sum := sha256.Sum256(data)
 return hex.EncodeToString(sum[:])
}
func portable(name string) bool {
 return fs.ValidPath(name) && name != "." && !strings.ContainsAny(name, `\:`) && !filepath.IsAbs(name)
}
func (l Ledger) Validate() error {
 if l.Schema!=1 || l.Module=="" || strings.ContainsAny(l.Module, "\r\n\x00") {
  return errors.New("invalid ownership ledger header")
 }
 seen:=map[string]bool{}
 for _,r:=range l.Resources {
  if !portable(r.Source)||!portable(r.Target)||r.Group=="" {return fmt.Errorf("invalid resource paths or group for %q",r.Target)}
  switch r.Mode {case Embedded,Publishable,ApplicationOwned,Disabled:default:return fmt.Errorf("unknown resource mode %q",r.Mode)}
  if r.Mode==Publishable || r.Mode==ApplicationOwned {
   if len(r.Hash)!=64 {return fmt.Errorf("missing sha256 for %s",r.Target)}
   if _,err:=hex.DecodeString(r.Hash);err!=nil{return fmt.Errorf("invalid sha256 for %s: %w",r.Target,err)}
  }
  key:=strings.ToLower(r.Target)
  if seen[key] {return fmt.Errorf("duplicate target %s",r.Target)}
  for old:=range seen {if strings.HasPrefix(key,old+"/")||strings.HasPrefix(old,key+"/"){return fmt.Errorf("overlapping target %s",r.Target)}}
  seen[key]=true
 }
 return nil
}
// inspect performs read-only preflight. All writers must independently use
// os.OpenRoot on Go 1.25+ to prevent symlink-swap races during execution.
func inspect(root,relative string)(string,error){
 if !portable(relative){return "",fmt.Errorf("invalid target %q",relative)}
 base,err:=filepath.Abs(root);if err!=nil{return "",err}
 current:=base
 parts:=strings.Split(relative,"/")
 for i,part:=range parts {
  current=filepath.Join(current,part)
  info,err:=os.Lstat(current)
  if errors.Is(err,fs.ErrNotExist){continue}
  if err!=nil{return "",err}
  if info.Mode()&os.ModeSymlink!=0{return "",fmt.Errorf("symlink in resource path %s",current)}
  if i<len(parts)-1&&!info.IsDir(){return "",fmt.Errorf("resource parent is not directory: %s",current)}
  if i==len(parts)-1&&!info.Mode().IsRegular(){return "",fmt.Errorf("resource target is not file: %s",current)}
 }
 return current,nil
}
// Plan never makes writes; callers must abort on Conflict or error.
// Existing user edits are never implicitly overwritten.
func Plan(root string,desired Ledger,previous *Ledger,contents map[string][]byte)([]Decision,error){
 if err:=desired.Validate();err!=nil{return nil,err}
 known:=map[string]Resource{}
 if previous!=nil{
  if err:=previous.Validate();err!=nil{return nil,err}
  if previous.Module!=desired.Module{return nil,errors.New("previous ledger belongs to another module")}
  for _,r:=range previous.Resources{known[r.Target]=r}
 }
 out:=make([]Decision,0,len(desired.Resources))
 for _,r:=range desired.Resources{
  decision:=Decision{Resource:r,Action:Skip}
  if r.Mode==Disabled||r.Mode==Embedded{out=append(out,decision);continue}
  src,ok:=contents[r.Source];if !ok||Digest(src)!=r.Hash{return nil,fmt.Errorf("bundled resource not verified: %s",r.Source)}
  target,err:=inspect(root,r.Target);if err!=nil{return nil,err}
  current,err:=os.ReadFile(target)
  switch{
  case errors.Is(err,fs.ErrNotExist):decision.Action=Create
  case err!=nil:return nil,err
  case Digest(current)==r.Hash:decision.Action=Preserve
  default:
   original,ok:=known[r.Target]
   switch{
   case !ok: decision.Action=Conflict;decision.Reason="untracked application file"
   case Digest(current)!=original.Hash:decision.Action=Conflict;decision.Reason="user-modified application file"
   case r.Mode==ApplicationOwned:decision.Action=Conflict;decision.Reason="application-owned files are not automatically updated"
   default:decision.Action=Update
   }
  }
  out=append(out,decision)
 }
 sort.Slice(out,func(i,j int)bool{return out[i].Resource.Target<out[j].Resource.Target})
 return out,nil
}
// PlanRemoval preserves application-owned and modified resources.
func PlanRemoval(root string,installed Ledger)([]Decision,error){
 if err:=installed.Validate();err!=nil{return nil,err}
 out:=make([]Decision,0,len(installed.Resources))
 for _,r:=range installed.Resources{
  d:=Decision{Resource:r,Action:Preserve}
  if r.Mode==Publishable{
   target,err:=inspect(root,r.Target);if err!=nil{return nil,err}
   data,err:=os.ReadFile(target)
   switch{case errors.Is(err,fs.ErrNotExist):d.Action=Skip
   case err!=nil:return nil,err
   case Digest(data)==r.Hash:d.Action=Remove
   default:d.Reason="user-modified application file"}
  }
  out=append(out,d)
 }
 return out,nil
}
