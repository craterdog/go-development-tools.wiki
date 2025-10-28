[<img src="https://craterdog.com/images/CraterDog.png" width="30%">](https://craterdog.com)

### Overview
This `github` project provides command-line tools for Go development projects
that want to follow the [Crater Dog Coding Conventions](Coding-Conventions).
It helps with the following types of Go programming tasks:
1. The creation of a Go `package_api.go` file containing an example class model
   definition.  This file should then be modified to contain the abstract type
   definitions for the desired class model using the example type definitions
   as a guideline.
1. The parsing, validation and reformatting of the updated Go `package_api.go` file.
   The file will be reformatted in a canonical way and any errors in the class
   model syntax flagged.
1. The generation of a concrete class implementation file for each abstract
   class defined in the `package_api.go` file.  The implementation files can then
   be updated to include the actual implementation of each method.
1. The generation of a Go `module_api.go` file that _promotes_ the exported
   interfaces for all the packages contained in the module.  Global functions
   may be added to the `module_api.go` file that make using the classes simpler.

In addition, this project provides support for the following language syntax
model related tasks:
1. The creation of a Crater Dog Syntax Notation™ `syntax.cdsn` file containing
   an example syntax model definition.  This file should then be modified to
   contain the actual rule and regular expression definitions for the desired
   language syntax model using the example definitions as a guideline.
1. The parsing, validation and reformatting of the updated `syntax.cdsn` file.
   The file will be reformatted in a canonical way and any errors in the syntax
   model flagged.
1. The generation of a set of a Go project defining an abstract syntax tree
   (AST), parser, validator and formatter for a files containing source code
   that conforms to the language syntax model defined in the `syntax.cdsn` file.

⚠️  Note: these tools were used to generate both the `go-class-model` and
`go-syntax-notation` modules.  This can be a bit confusing since the
`go-development-tools` module (this module) depends on both these projects.  It
is the classic "chicken and egg" problem, and was solved in a similar way to how
the Go compiler was written and compiled using Go.

### Getting Started
To install the development tools do the following:
```console
$ git clone git@github.com:craterdog/go-development-tools.git
Cloning into 'go-development-tools'...

$ cd go-development-tools

$ ls
LICENSE		bin		go.mod		src
README.md	etc		go.sum		tst

$ etc/build.sh
Removing the old binaries...
Done.

Updating the dependencies...
Done.

Compiling the following language syntax tools:
  create-syntax
  format-syntax
  generate-project
Done.

Compiling the following class model tools:
  create-model
  format-model
  generate-classes
  generate-module
Done.

```

To learn how to use each command-line tool, click on links listed in the side
bar in the upper right corner [↗️](Home) of this page.
