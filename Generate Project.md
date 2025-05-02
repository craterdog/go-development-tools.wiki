<img src="https://craterdog.com/images/CraterDog.png" width="30%">

### Overview
A Crater Dog Syntax Notation™ file (`syntax.cdsn`) can be used to generate a
new Go project `module` and its associated `AST` and `grammar` packages using
the `bin/generate-project` tool.

![Project Generation](https://raw.githubusercontent.com/wiki/craterdog/go-code-generation/docs/images/Project%20Generation.jpg)

### Usage
Here is a quick example of its usage:
```console
$ bin/generate-project
Tool: bin/generate-project v7.0.1
  Usage: bin/generate-project <moduleName> <wikiPath> <directory>

$ module=go-class-model
$ moduleName=github.com/craterdog/${module}/v7
$ wikiPath=https://github.com/craterdog/${module}/wiki
$ directory=./tst/${module}

$ bin/generate-project ${moduleName} ${wikiPath} ${directory}/v7/
Tool: bin/generate-project v7.0.1
  Parsing ./tst/go-class-model/v7/syntax.cdsn...
  Validating the syntax...
  Generating ./tst/go-class-model/v7/ast/package_spec.go...
  Generating ./tst/go-class-model/v7/grammar/package_spec.go...
  Generating ./tst/go-class-model/v7/module_spec.go...
Done.

$ gofmt -w tst  # Run go fmt on the generated test files.
```
⚠️  Any errors in the format of the `syntax.cdsn` file will be flagged.

The generated module can then be used to parse, validate and reformat any source
file written in that language.

![Source Reformatting](https://raw.githubusercontent.com/wiki/craterdog/go-development-tools/docs/images/Source%20Reformatting.jpg)

⚠️  Note that the validator and formatter classes will require customizations to
handle any semantic and formatting requirements that are specific to the
language.

