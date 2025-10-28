[<img src="https://craterdog.com/images/CraterDog.png" width="30%">](https://craterdog.com)

### Overview
A new example `syntax.cdsn` syntax model file can be created using the
`create-syntax` command.

### Usage
Here is a quick example of its usage:
```console
$ bin/create-syntax
Tool: bin/create-syntax v8.x.0
  Usage: bin/create-syntax <directory>

$ module=go-example-project/v2
$ directory=./tst/${module}

$ bin/create-syntax ${directory}
Tool: bin/create-syntax v8.x.0
  Generating ./tst/go-example-project/v2/syntax.cdsn...
Done.
```

Click [here](https://github.com/craterdog/go-development-tools/blob/main/tst/go-example-project/v2/syntax.cdsn)
to see an example `syntax.cdsn` syntax model file.
