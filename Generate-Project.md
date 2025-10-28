[<img src="https://craterdog.com/images/CraterDog.png" width="30%">](https://craterdog.com)

### Overview
A Crater Dog Syntax Notation™ file (`syntax.cdsn`) can be used to generate a
new Go project `module` and its associated `AST` and `grammar` packages using
the `bin/generate-project` tool.

![Project Generation](https://raw.githubusercontent.com/wiki/craterdog/go-code-generation/docs/images/ProjectGeneration.jpg)

### Usage
Here is a quick example of its usage:
```console
$ bin/generate-project
Tool: bin/generate-project v8.x.0
  Usage: bin/generate-project <moduleName> <wikiPath> <directory>

$ module=go-example-project/v2
$ moduleName=github.com/craterdog/${module}
$ wikiPath=https://github.com/craterdog/go-example-project/wiki
$ directory=./tst/${module}

$ bin/generate-project ${moduleName} ${wikiPath} ${directory}
Tool: bin/generate-project v8.x.0
  Parsing ./tst/go-example-project/v2/syntax.cdsn...
  Validating the syntax...
  Generating ./tst/go-example-project/v2/ast/package_api.go...
  Generating ./tst/go-example-project/v2/grammar/package_api.go...
  Generating ./tst/go-example-project/v2/module_api.go...
Done.

$ cd ${directory}
$ gofmt -w .

$ cat <<EOF > go.mod
module ${moduleName}

go 1.25
EOF

$ go mod tidy

```
⚠️  Any errors in the format of the `syntax.cdsn` file will be flagged.

The generated module can then be used to parse, validate and reformat any source
file written in that language.

![Source Reformatting](https://raw.githubusercontent.com/wiki/craterdog/go-code-generation/docs/images/SourceReformatting.jpg)

⚠️  Note that the validator and formatter classes will require customizations to
handle any semantic and formatting requirements that are specific to the
language.

