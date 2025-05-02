<img src="https://craterdog.com/images/CraterDog.png" width="30%">

### Overview
The `package_spec.go` files within each package directory for a module can be used to
generate a `module_spec.go` file—located in the main directory of the module—using
the bin/generate-module tool.

![Module Generation](https://raw.githubusercontent.com/wiki/craterdog/go-code-generation/docs/images/Module%20Generation.jpg)

The generated `module_spec.go` file _promotes_ the package exports from each package
to the module level.

### Usage
Here is a quick example of its usage:

```console
$ bin/generate-module
Tool: bin/generate-module v7.0.1
  Usage: bin/generate-module <moduleName> <wikiPath> <directory> <package>+

$ module=go-collection-framework
$ moduleName=github.com/craterdog/${module}/v7
$ wikiPath=https://github.com/craterdog/${module}/wiki
$ directory=./tst/${module}

$ bin/generate-module ${moduleName} ${wikiPath} ${directory}/v7/ agent collection
Tool: bin/generate-module v7.0.1
  Analyzing the following packages...
    agent/package_spec.go
    collection/package_spec.go
  Generating the module_spec.go file...
Done.

$ gofmt -w tst  # Run go fmt on the generated test files.
```
The generated `module_spec.go` file is fully functional and requires no additional
changes to be used.  However, global functions may be added if desired.

