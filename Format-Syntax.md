[<img src="https://craterdog.com/images/CraterDog.png" width="30%">](https://craterdog.com)

#### Format Syntax
An existing syntax notation file can be parsed, validated and reformatted using
the `bin/format-syntax` tool.

![Syntax Reformatting](https://raw.githubusercontent.com/wiki/craterdog/go-syntax-notation/docs/images/SyntaxReformatting.jpg)

Here is a quick example of its usage:
```console
$ bin/format-syntax
Tool: bin/format-syntax v8.x.0
  Usage: bin/format-syntax <syntaxFile>

$ module=go-example-project/v2
$ directory=./tst/${module}

$ bin/format-syntax ${directory}/syntax.cdsn
Tool: bin/format-syntax v8.x.0
  Parsing ./tst/go-example-project/v2/syntax.cdsn...
  Validating the syntax...
  Formatting the syntax file...
Done.
```
⚠️  Any errors in the format of the `syntax.cdsn` file will be flagged.
