<img src="https://craterdog.com/images/CraterDog.png" width="30%">

### Overview
A new example `syntax.cdsn` syntax model file can be created using the
`create-syntax` command.

### Usage
Here is a quick example of its usage:
```console
$ bin/create-syntax
Tool: bin/create-syntax v7.0.1
  Usage: bin/create-syntax <directory>

$ module=go-example-project
$ directory=./tst/${module}

$ bin/create-syntax ${directory}
Tool: bin/create-syntax v7.0.1
  Generating ./tst/go-example-project/v2/syntax.cdsn...
Done.
```

Click [here](https://raw.githubusercontent.com/craterdog/go-development-tools/refs/heads/main/tst/go-example-project/v2/syntax.cdsn)
to see an example `syntax.cdsn` syntax model file.
