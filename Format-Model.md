[<img src="https://craterdog.com/images/CraterDog.png" width="30%">](https://craterdog.com)

### Overview
An existing `package_api.go` class model file can be parsed, validated and
reformatted using the `bin/format-model` tool.

![Model Reformatting](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/ModelReformatting.jpg)

### Usage
Here is a quick example of its usage:
```console
$ bin/format-model
Tool: bin/format-model v8.x.0
  Usage: bin/format-model <modelFile>

$ module=go-example-package/v2
$ directory=./tst/${module}
$ packageName=example

$ bin/format-model ${directory}/${packageName}/package_api.go
Tool: bin/format-model v8.x.0
  Parsing the following model file:
    ./tst/go-example-package/v2/example/package_api.go
  Validating the model...
  Formatting the model file...
Done.
```
⚠️  Any errors in the format of the `package_api.go` file will be flagged.
