<img src="https://craterdog.com/images/CraterDog.png" width="30%">

### Overview
An existing `package_spec.go` class model file can be parsed, validated and
reformatted using the `bin/format-model` tool.

![Model Formatting](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/Model%20Formatting.jpg)

### Usage
Here is a quick example of its usage:
```console
$ bin/format-model
Tool: bin/format-model v7.0.1
  Usage: bin/format-model <modelFile>

$ bin/format-model tst/go-collection-framework/v7/collection/package_spec.go
Tool: bin/format-model v7.0.1
  Parsing the following model file:
    ./tst/go-collection-framework/v7/collection/package_spec.go
  Validating the model...
  Formatting the model file...
Done.
```
⚠️  Any errors in the format of the `package_spec.go` file will be flagged.
