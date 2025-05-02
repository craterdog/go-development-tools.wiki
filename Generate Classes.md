<img src="https://craterdog.com/images/CraterDog.png" width="30%">

### Overview
A valid `package_spec.go` class model can be used to generate a class template for
the concrete class implementation of each abstract class defined in the class
model using the `bin/generate-classes` tool.

![Classes Generation](https://raw.githubusercontent.com/wiki/craterdog/go-code-generation/docs/images/Classes%20Generation.jpg)

### Usage
Here is a quick example of its usage:
```console
$ bin/generate-classes
Tool: bin/generate-classes v7.0.1
  Usage: bin/generate-classes <moduleName> <directory> <packageName>

$ module=go-collection-framework
$ directory=./tst/${module}
$ moduleName=github.com/craterdog/${module}/v7

$ bin/generate-classes ${moduleName} ${directory}/v7/ collection
Tool: bin/generate-classes v7.0.1
  Validating the package_spec.go file...
  Generating the following classes...
    collection/Association.go
    collection/Catalog.go
    collection/List.go
    collection/Queue.go
    collection/Set.go
    collection/Stack.go
Done.

$ gofmt -w tst  # Run go fmt on the generated test files.
```
⚠️  Any errors in the format of the `package_spec.go` file will be flagged.

Each generated template class defines the full implementation of as many methods
and functions as possible, and provides a skeleton implementation for the rest
of the concrete class.  The locations in the generated code requiring custom
implementations are marked with "TBD".

