[<img src="https://craterdog.com/images/CraterDog.png" width="30%">](https://craterdog.com)

### Overview
A new example `package_api.go` class model file can be created using the
`create-model` command.

### Usage
Here is a quick example of its usage:
```console
$ bin/create-model
Tool: bin/create-model v8.x.0
  Usage: bin/create-model <moduleName> <wikiPath> <packageName> <directory>

$ module=go-example-package/v2
$ moduleName=github.com/craterdog/${module}
$ wikiPath=https://github.com/craterdog/go-example-package/wiki
$ packageName=example
$ directory=./tst/${module}

$ bin/create-model ${moduleName} ${wikiPath} ${packageName} ${directory}
Tool: bin/create-model v8.x.0
  Generating ./tst/go-example-package/v2/example/package_api.go...
Done.
```

Click [here](https://github.com/craterdog/go-development-tools/blob/main/tst/go-example-package/v2/example/package_api.go)
to see an example `package_api.go` class model file.
