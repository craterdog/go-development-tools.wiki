<img src="https://craterdog.com/images/CraterDog.png" width="30%">

### Overview
This `github` project provides command-line tools for Go development projects
that want to follow the
[Crater Dog Coding Conventions](https://github.com/craterdog/go-class-model/wiki/Coding-Conventions).
It helps with the following types of programming tasks:
 * The parsing, validation and reformatting of a Go `Package.go` file containing
   a class model definition;
 * The generation of a class template file for each class defined in a
   `Package.go` file;
 * The generation of a Go `Module.go` file that _promotes_ the exported
   interfaces for all the packages in the module;
 * The parsing, validation and reformatting of a Crater Dog Syntax Notation™
   `Syntax.cdsn` file containing a language syntax specification;
 * And the generation of a set of packages defining a parser, validator and
   formatter for a specific `Syntax.cdsn` file.

⚠️  Note: these tools were used to generate both the `go-class-model` and
`go-syntax-notation` modules.  This can be a bit confusing since the
`go-development-tools` module depends on both these projects.  It is a "chicken
and egg" problem that was solved in a similar way to how the Go compiler was
written using Go.

### Getting Started
To install the development tools do the following:
```console
$ git clone git@github.com:craterdog/go-development-tools.git
Cloning into 'go-development-tools'...

$ cd go-development-tools

$ ls
LICENSE        etc             go.sum          tst
README.md      go.mod          src

$ etc/test.sh
Removing the old binaries...
Done.

Compiling the following tools:
  format-model
  format-syntax
  generate-classes
  generate-module
  generate-project
Done.

Tool: bin/format-syntax v6.3.0
  Parsing ./tst/go-syntax-notation/v6/Syntax.cdsn...
  Validating the syntax...
  Formatting the syntax file...
Done.

Tool: bin/generate-project v6.3.0
  Parsing ./tst/go-syntax-notation/v6/Syntax.cdsn...
  Validating the syntax...
  Generating ./tst/go-syntax-notation/v6/ast/Package.go...
  Generating ./tst/go-syntax-notation/v6/grammar/Package.go...
  Generating ./tst/go-syntax-notation/v6/Module.go...
Done.

Tool: bin/generate-module v6.3.0
Done.

Tool: bin/format-syntax v6.3.0
  Parsing ./tst/go-class-model/v5/Syntax.cdsn...
  Validating the syntax...
  Formatting the syntax file...
Done.

Tool: bin/generate-project v6.3.0
  Parsing ./tst/go-class-model/v5/Syntax.cdsn...
  Validating the syntax...
  Generating ./tst/go-class-model/v5/ast/Package.go...
  Generating ./tst/go-class-model/v5/grammar/Package.go...
  Generating ./tst/go-class-model/v5/Module.go...
Done.

Tool: bin/generate-module v6.3.0
Done.

Tool: bin/format-model v6.3.0
  Parsing the following model file:
    ./tst/go-collection-framework/v5/agent/Package.go
  Validating the model...
  Formatting the model file...
Done.

Tool: bin/format-model v6.3.0
  Parsing the following model file:
    ./tst/go-collection-framework/v5/collection/Package.go
  Validating the model...
  Formatting the model file...
Done.

Tool: bin/generate-classes v6.3.0
  Validating the Package.go file...
  Generating the following classes...
    agent/collator.go
    agent/iterator.go
    agent/sorter.go
Done.

Tool: bin/generate-classes v6.3.0
  Validating the Package.go file...
  Generating the following classes...
    collection/association.go
    collection/catalog.go
    collection/list.go
    collection/queue.go
    collection/set.go
    collection/stack.go
Done.

Tool: bin/generate-module v6.3.0
Done.
```
