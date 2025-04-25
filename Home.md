<img src="https://craterdog.com/images/CraterDog.png" width="30%">

### Overview
This `github` project provides command-line tools for Go development projects.
It helps with the following types of programming tasks:
 * the parsing, validation and formatting of a Go `Package.go` file containing
   a class model definition;
 * the generation of a class template file for each class defined in a
   `Package.go` file;
 * the generation of a Go `Module.go` file that _promotes_ the exported
   interfaces for all the packages in the module;
 * the parsing, validation and formatting of a Crater Dog Syntax Notation™
   `Syntax.cdsn` file containing a language grammar definition;
 * the generation of a set of packages defining a parser, validator and
   formatter for a `Syntax.cdsn` file.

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

Tool: bin/generate-module v6.3.0
Done.

Tool: bin/generate-classes v6.3.0
  Validating the Package.go file...
Done.

Tool: bin/generate-classes v6.3.0
  Validating the Package.go file...
Done.

$ ls bin
format-model            generate-classes        generate-project
format-syntax           generate-module
```

### Class Model Tools
A Go class model is defined in the `Package.go` file located in each package
directory.  Each `Package.go` file must follow the Crater Dog Coding Conventions
defined [here](https://github.com/craterdog/go-class-model/wiki/Coding-Conventions).

#### Format Model
An existing `Package.go` file can be parsed, validated and reformatted using the
`bin/format-model` tool.  Here is a quick example of its usage:
```console
$ bin/format-model
Tool: bin/format-model v6.3.0
  Usage: bin/format-model <modelFile>

$ bin/format-model tst/go-collection-framework/v5/collection/Package.go
Tool: bin/format-model v6.3.0
  Parsing the following model file:
    tst/go-collection-framework/v5/collection/Package.go
  Validating the model...
  Formatting the model file...
Done.
```
Any errors in the format of the `Package.go` file will be flagged.

#### Generate Classes
A valid `Package.go` class model can be used to generate templates for the
concrete class implementations of the model using the `bin/generate-classes`
tool.

![Classes Generation](https://raw.githubusercontent.com/wiki/craterdog/go-development-tools/docs/images/Classes%20Generation.jpg)

Here is a quick example of its usage:
```console
$ bin/generate-classes
Tool: bin/generate-classes v6.3.0
  Usage: bin/generate-classes <moduleName> <directory> <packageName>

$ module=go-collection-framework

$ directory=./tst/${module}

$ moduleName=github.com/craterdog/${module}/v5

$ bin/generate-classes ${moduleName} ${directory}/v5/ collection
Tool: bin/generate-classes v6.3.0
  Validating the Package.go file...
Done.
```
The generated classes define a skeleton for each concrete class and fill in the
implementations of as many methods and functions as possible.

#### Generate Module
The `Package.go` files within each package directory can be used to generate a
`Module.go` file located in the main directory using the bin/generate-module
tool.  The `Module.go` file _promotes_ the package exports from each package to
the module level.  Here is a quick example of its usage:
```console
$ bin/generate-module
Tool: bin/generate-module v6.3.0
  Usage: bin/generate-module <moduleName> <wikiPath> <directory> <package>+

$ module=go-collection-framework

$ moduleName=github.com/craterdog/${module}/v5

$ wikiPath=https://github.com/craterdog/${module}/wiki

$ directory=./tst/${module}

$ bin/generate-module ${moduleName} ${wikiPath} ${directory}/v5/ agent collection
Tool: bin/generate-module v6.3.0
Done.
```
The generated `Module.go` file is fully functional and requires no additional
changes to be used.  Global functions may be added if desired.

### Syntax Model Tools
A [Crater Dog Syntax Notation™](https://github.com/craterdog/go-syntax-notation/wiki)
file (`Syntax.cdsn`) defines a language grammar.  It can be used to generate a
Go module that supports the parsing, validating and reformatting of any file
that is based on the language grammar.

#### Format Syntax
An existing language grammar file can be parsed, validated and reformatted using the
`bin/format-syntax` tool.  Here is a quick example of its usage:
```console
$ bin/format-syntax
Tool: bin/format-syntax v6.3.0
  Usage: bin/format-syntax <syntaxFile>

$ bin/format-syntax tst/go-syntax-notation/v6/Syntax.cdsn
Tool: bin/format-syntax v6.3.0
  Parsing tst/go-syntax-notation/v6/Syntax.cdsn...
  Validating the syntax...
  Formatting the syntax file...
Done.
```
Any errors in the format of the language grammar will be flagged.

#### Generate Project
A Crater Dog Syntax Notation™ (`Syntax.cdsn`) file can be used to generate a
new Go project `module` and its associated `AST` and `grammar` packages using
the `bin/generate-project` tool.  The generated module can then be used to
parse, validate and format any source file that uses that notation.  Here is a
quick example of its usage:
```console
$ bin/generate-project
Tool: bin/generate-project v6.3.0
  Usage: bin/generate-project <moduleName> <wikiPath> <directory>

$ module=go-class-model

$ moduleName=github.com/craterdog/${module}/v5

$ wikiPath=https://github.com/craterdog/${module}/wiki

$ directory=./tst/${module}

$ bin/generate-project ${moduleName} ${wikiPath} ${directory}/v5/
Tool: bin/generate-project v6.3.0
  Parsing ./tst/go-class-model/v5/Syntax.cdsn...
  Validating the syntax...
  Generating ./tst/go-class-model/v5/ast/Package.go...
  Generating ./tst/go-class-model/v5/grammar/Package.go...
  Generating ./tst/go-class-model/v5/Module.go...
Done.
```

⚠️  Note: this tool was used to generate both the `go-class-model` and
`go-syntax-notation` modules.  This can be a bit confusing since the
`go-development-tools` module depends on both these projects.  It is a "chicken
and egg" problem that was solved in a similar way to how the Go compiler was
written using Go.
