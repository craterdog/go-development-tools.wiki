<img src="https://craterdog.com/images/CraterDog.png" width="30%">

#### Format Syntax
An existing syntax notation file can be parsed, validated and reformatted using
the `bin/format-syntax` tool.

![Syntax Reformatting](https://raw.githubusercontent.com/wiki/craterdog/go-development-tools/docs/images/Syntax%20Reformatting.jpg)

Here is a quick example of its usage:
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
⚠️  Any errors in the format of the `Syntax.cdsn` file will be flagged.
