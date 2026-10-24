package scaffold

import (
 "go/ast"
 "go/parser"
 "go/token"
 "reflect"
 "testing"
)

func TestPublicationGroupSelection(t *testing.T){
 groups,err:=ParsePublicationGroups("stubs, provider,config,provider")
 if err!=nil {t.Fatal(err)}
 if !reflect.DeepEqual(groups,[]string{"config","provider","stubs"}){t.Fatalf("unexpected groups %v",groups)}
 none,err:=ParsePublicationGroups("none")
 if err!=nil||len(none)!=0{t.Fatalf("none selection: %v %v",none,err)}
 for _,bad:=range []string{"", "config,,stubs","auth","migrations,invalid"}{
  if _,err:=ParsePublicationGroups(bad);err==nil{t.Errorf("accepted invalid publish selection %q",bad)}
 }
}

func TestPublicationMetadataIsGeneratedPerPackage(t *testing.T){
 source:=[]byte("package metadata\nconst (\n PublishConfig = true\n PublishProvider = true\n PublishStubs = true\n PublishMigrations = true\n)\n")
 generated,err:=setPublication(source,[]string{"config","stubs"})
 if err!=nil{t.Fatal(err)}
 if !publicationFlag(generated,"PublishConfig",true) || !publicationFlag(generated,"PublishMigrations",false){t.Fatalf("publication flags not rewritten: %s",generated)}
 if _,err:=parser.ParseFile(token.NewFileSet(),"metadata.go",generated,0);err!=nil{t.Fatal(err)}
 if _,err:=setPublication([]byte("package metadata\n"),nil);err==nil{t.Fatal("missing flags should fail")}
}

func publicationFlag(source []byte,name string,want bool) bool {
 file,err:=parser.ParseFile(token.NewFileSet(),"metadata.go",source,0)
 if err!=nil{return false}
 found:=false
 ast.Inspect(file,func(n ast.Node)bool{
  spec,ok:=n.(*ast.ValueSpec);if !ok{return true}
  for i,ident:=range spec.Names {if ident.Name==name && i<len(spec.Values){v,ok:=spec.Values[i].(*ast.Ident);found=ok && v.Name==map[bool]string{true:"true",false:"false"}[want]}}
  return true
 })
 return found
}
