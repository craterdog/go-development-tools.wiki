[<img src="https://craterdog.com/images/CraterDog.png" width="30%">](https://craterdog.com)

### Overview
A valid `package_api.go` class model can be used to generate a class template for
the concrete class implementation of each abstract class defined in the class
model using the `bin/generate-classes` tool.

![Classes Generation](https://raw.githubusercontent.com/wiki/craterdog/go-code-generation/docs/images/ClassesGeneration.jpg)

### Usage
Here is a quick example of its usage:
```console
$ bin/generate-classes
Tool: bin/generate-classes v8.x.0
  Usage: bin/generate-classes <moduleName> <directory> <packageName>

$ module=go-example-package/v2
$ moduleName=github.com/craterdog/${module}
$ directory=./tst/${module}
$ packageName=example

$ bin/generate-classes ${moduleName} ${directory} ${packageName}
Tool: bin/generate-classes v8.x.0
  Validating the package_api.go file...
  Generating the following classes...
    example/Angle.go
    example/Array.go
    example/Association.go
    example/Catalog.go
    example/Iterator.go
Done.

$ cd ${directory}
$ gofmt -w .

$ cat <<EOF > go.mod
module ${moduleName}

go 1.25
EOF

$ go mod tidy
```
⚠️  Any errors in the format of the `package_api.go` file will be flagged.

Each generated template class defines the full implementation of as many methods
and functions as possible, and provides a skeleton implementation for the rest
of the concrete class.  The locations in the generated code requiring custom
implementations are marked with "TBD".

