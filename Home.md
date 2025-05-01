<img src="https://craterdog.com/images/CraterDog.png" width="30%">

### Overview
This `github` project provides command-line tools for Go development projects
that want to follow the [Crater Dog Coding Conventions](Coding-Conventions).
It helps with the following types of Go programming tasks:
1. The creation of a Go `package_spec.go` file containing an example class model
   definition.  This file should then be modified to contain the abstract type
   definitions for the desired class model using the example type definitions
   as a guideline.
1. The parsing, validation and reformatting of the updated Go `package_spec.go` file.
   The file will be reformatted in a canonical way and any errors in the class
   model syntax flagged.
1. The generation of a concrete class implementation file for each abstract
   class defined in the `package_spec.go` file.  The implementation files can then
   be updated to include the actual implementation of each method.
1. The generation of a Go `module_spec.go` file that _promotes_ the exported
   interfaces for all the packages contained in the module.  Global functions
   may be added to the `module_spec.go` file that make using the classes simpler.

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
etc      go.sum    README.md   tst
go.mod   LICENSE   src

$ etc/test.sh
Removing the old binaries...
Done.

Compiling the following tools:
  create-syntax
  format-syntax
  create-model
  format-model
  generate-classes
  generate-module
  generate-project
Done.

Tool: bin/format-syntax v6.7.0
  Parsing ./tst/go-syntax-notation/v6/syntax.cdsn...
  Validating the syntax...
  Formatting the syntax file...
Done.

Tool: bin/generate-project v6.7.0
  Parsing ./tst/go-syntax-notation/v6/syntax.cdsn...
  Validating the syntax...
  Generating ./tst/go-syntax-notation/v6/ast/package_spec.go...
  Generating ./tst/go-syntax-notation/v6/grammar/package_spec.go...
  Generating ./tst/go-syntax-notation/v6/module_spec.go...
Done.

Tool: bin/generate-module v6.7.0
Done.

Tool: bin/format-syntax v6.7.0
  Parsing ./tst/go-class-model/v5/syntax.cdsn...
  Validating the syntax...
  Formatting the syntax file...
Done.

Tool: bin/generate-project v6.7.0
  Parsing ./tst/go-class-model/v5/syntax.cdsn...
  Validating the syntax...
  Generating ./tst/go-class-model/v5/ast/package_spec.go...
  Generating ./tst/go-class-model/v5/grammar/package_spec.go...
  Generating ./tst/go-class-model/v5/module_spec.go...
Done.

Tool: bin/generate-module v6.7.0
Done.

Tool: bin/format-model v6.7.0
  Parsing the following model file:
    ./tst/go-collection-framework/v5/agent/package_spec.go
  Validating the model...
  Formatting the model file...
Done.

Tool: bin/format-model v6.7.0
  Parsing the following model file:
    ./tst/go-collection-framework/v5/collection/package_spec.go
  Validating the model...
  Formatting the model file...
Done.

Tool: bin/generate-classes v6.7.0
  Validating the package_spec.go file...
  Generating the following classes...
    agent/collator.go
    agent/iterator.go
    agent/sorter.go
Done.

Tool: bin/generate-classes v6.7.0
  Validating the package_spec.go file...
  Generating the following classes...
    collection/association.go
    collection/catalog.go
    collection/list.go
    collection/queue.go
    collection/set.go
    collection/stack.go
Done.

Tool: bin/generate-module v6.7.0
  Analyzing the following packages...
    ast/package_spec.go
    grammar/package_spec.go
  Generating the module_spec.go file...
Done.

Tool: bin/create-syntax v6.7.0
  Generating ./tst/go-example-project/v2//syntax.cdsn...
Done.

Tool: bin/format-syntax v6.7.0
  Parsing ./tst/go-example-project/v2/syntax.cdsn...
  Validating the syntax...
  Formatting the syntax file...
Done.

Tool: bin/create-model v6.7.0
  Generating ./tst/go-example-project/v2/example/package_spec.go...
Done.

Tool: bin/format-model v6.7.0
  Parsing the following model file:
    ./tst/go-example-project/v2/example/package_spec.go
  Validating the model...
  Formatting the model file...
Done.
```
