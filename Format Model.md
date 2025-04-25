<img src="https://craterdog.com/images/CraterDog.png" width="30%">

### Overview

#### Format Model
An existing `Package.go` class model file can be parsed, validated and
reformatted using the `bin/format-model` tool.

![Model Reformatting](https://raw.githubusercontent.com/wiki/craterdog/go-development-tools/docs/images/Model%20Reformatting.jpg)

Here is a quick example of its usage:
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
⚠️  Any errors in the format of the `Package.go` file will be flagged.
