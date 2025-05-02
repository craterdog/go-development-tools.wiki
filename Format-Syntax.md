<img src="https://craterdog.com/images/CraterDog.png" width="30%">

#### Format Syntax
An existing syntax notation file can be parsed, validated and reformatted using
the `bin/format-syntax` tool.

![Syntax Reformatting](https://raw.githubusercontent.com/wiki/craterdog/go-syntax-notation/docs/images/Syntax%20Reformatting.jpg)

Here is a quick example of its usage:
```console
$ bin/format-syntax
Tool: bin/format-syntax v7.1.0
  Usage: bin/format-syntax <syntaxFile>

$ bin/format-syntax tst/go-syntax-notation/v7/syntax.cdsn
Tool: bin/format-syntax v7.1.0
  Parsing tst/go-syntax-notation/v7/syntax.cdsn...
  Validating the syntax...
  Formatting the syntax file...
Done.
```
⚠️  Any errors in the format of the `syntax.cdsn` file will be flagged.
