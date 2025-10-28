[<img src="https://craterdog.com/images/CraterDog.png" width="30%">](https://craterdog.com)

### Overview
The `package_api.go` files within each package directory for a module can be used to
generate a `module_api.go` file—located in the main directory of the module—using
the bin/generate-module tool.

![Module Generation](https://raw.githubusercontent.com/wiki/craterdog/go-code-generation/docs/images/ModuleGeneration.jpg)

The generated `module_api.go` file _promotes_ the package exports from each package
to the module level.

### Usage
Here is a quick example of its usage:

```console
$ bin/generate-module
Tool: bin/generate-module v8.x.0
  Usage: bin/generate-module <moduleName> <wikiPath> <directory> <package>+

$ module=go-example-package/v2
$ moduleName=github.com/craterdog/${module}
$ wikiPath=https://github.com/craterdog/go-example-package/wiki
$ directory=./tst/${module}
$ packageName=example

$ bin/generate-module ${moduleName} ${wikiPath} ${directory} ${packageName}
Tool: bin/generate-module v8.x.0
  Analyzing the following packages...
    example/package_api.go
  Generating the module_api.go file...
Done.

$ cd ${directory}
$ gofmt -w .

$ cat <<EOF > go.mod
module ${moduleName}

go 1.25
EOF

$ go mod tidy

```
The generated `module_api.go` file is fully functional and requires no additional
changes to be used.  However, global functions may be added if desired.

