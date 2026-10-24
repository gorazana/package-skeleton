package scaffold

import (
 "fmt"
 "os"
 "sort"
)

func libraryFiles(root *os.Root, result Result) ([]file, error) {
 license, err := root.ReadFile("LICENSE")
 if err != nil { return nil, fmt.Errorf("library license: %w",err) }
 sources := map[string]string{
  "go.mod": "module "+result.Module+"\n\ngo 1.25.0\n",
  "package.gorazana.json": fmt.Sprintf("{\"schema\":1,\"module\":%q,\"name\":%q,\"family\":\"library\",\"delivery\":\"embedded\",\"capabilities\":[],\"components\":{}}\n",result.Module,result.Package),
  "package.go": "// Package "+result.Package+" "+result.Description+"\npackage "+result.Package+"\n",
  "package_test.go": "package "+result.Package+"\n\nimport \"testing\"\n\nfunc TestPackageCompiles(t *testing.T) {}\n",
  "README.md": "# "+RepositoryName(result.Module)+"\n\n"+result.Description+"\n\nModule: "+result.Module+"\n\nEmbedded Go library: no Goravel dependency or published resources.\n",
  ".gitignore": "/vendor/\n/.build/\n",
 }
 for target,source := range map[string]string{
  ".github/workflows/ci.yml":"internal/scaffold/templates/library/ci.yml",
  ".github/workflows/publish.yml":"internal/scaffold/templates/library/publish.yml",
  ".github/dependabot.yml":"internal/scaffold/templates/library/dependabot.yml",
  "CONTRIBUTING.md":"CONTRIBUTING.md",
  "SECURITY.md":"SECURITY.md",
 } {
  content,err:=root.ReadFile(source)
  if err!=nil{return nil,fmt.Errorf("library template %s: %w",source,err)}
  sources[target]=string(content)
 }
 files:=make([]file,0,len(sources)+1)
 for name,content:=range sources { files=append(files,file{name:name,data:[]byte(content),mode:0644}) }
 files=append(files,file{name:"LICENSE",data:license,mode:0644})
 sort.Slice(files,func(i,j int)bool{return files[i].name<files[j].name})
 return files,nil
}
