<img src="https://craterdog.com/images/CraterDog.png" width="30%">

### Overview
A new example `package_spec.go` class model file can be created using the
`create-model` command.

### Usage
Here is a quick example of its usage:
```console
$ bin/create-model
Tool: bin/create-model v7.0.1
  Usage: bin/create-model <moduleName> <wikiPath> <packageName> <directory>

$ module=go-example-project
$ moduleName=github.com/craterdog/${module}/v2
$ wikiPath=https://github.com/craterdog/${module}/wiki
$ packageName=example
$ directory=./tst/${module}

$ bin/create-model ${moduleName} ${wikiPath} ${packageName} ${directory}
Tool: bin/create-model v7.0.1
  Generating ./tst/go-example-project/v2/example/package_spec.go...
Done.
```

Click [here](https://raw.githubusercontent.com/craterdog/go-development-tools/refs/heads/main/tst/go-example-project/v2/example/package_spec.go)
to see an example `package_spec.go` class model file.
