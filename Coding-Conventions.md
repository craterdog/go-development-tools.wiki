[<img src="https://craterdog.com/images/CraterDog.png" width="30%">](https://craterdog.com)

## TL;DR
This document:
 * Suggests [words to live by](#words-to-live-by) for secure, consistent,
   maintainable Go code;
 * Defines a [class-based approach](#class-based-approach) residing on top of
   the Go programming language;
 * Provides [code examples](#code-examples) that demonstrate this class-based
   approach;
 * And recommends a template-driven [code generator](#code-generation) which
   generates concrete class files that follow these coding conventions.

⚠️  This _alert_ symbol is used throughout the document to highlight novel
concepts and to point out places where our coding conventions differ from the
conventions recommended by the Go development team.  A reader who is very
familiar with the Go language may want to focus their attention on the sections
highlighted in this manner.

![Go Module](https://raw.githubusercontent.com/wiki/craterdog/go-class-model/docs/images/GoModule.jpg)

A quick example:
```go
import (
	exa "example"
)

// Retrieve an abstract reference to a concrete class.
var class = exa.ArrayClass[string]()

// Construct an instance of the class.
var array = class.Array(
	[]string{
		"alpha",
		"beta",
		"gamma",
		"delta",
	},
)

// Call a method on the instance.
array.SortValuesWithRanker(
	func(
		first string,
		second string,
	) exa.Rank {
		switch {
		case first < second:
			return exa.LesserRank
		case first > second:
			return exa.GreaterRank
		default:
			return exa.EqualRank
		}
	},
)

// array: ["alpha" "beta" "delta" "gamma"]
fmt.Printf("array: %q\n", array)
```
⚠️  In this document we use the more common term "array" to refer to what the Go
language refers to as a "slice".  The reason is that in general it is better to
use Go slices verses Go arrays.  A slice is passed by value but t references its
underlying array so that any changes made to the values in the array via the
slice are preserved.

## Overview
This document defines the coding conventions and idioms that are used in all
_Crater Dog Technologies™_ (aka "craterdog") `github` projects.  It also
describes how to use a code generation tool to generate the concrete class
implementations for each abstract class declared in a `package_api.go` file for
the Go package providing the classes.

The Go programming language is fairly simple and runs efficiently on most
platforms.  But it is a low-level language like C—so we define a higher-level,
class-based model on top of the basic Go `type`, `struct`, `interface`, and
`func` language constructs to make it easier to write and maintain good Go code:
 * A _class declaration_ declares the set of methods that allow access to all
   class-level constructors, constants and functions so that there wont be any
   name collisions between classes declared within the same package.
 * An _instance declaration_ declares the set of methods that allow each
   instance of a class to be accessed and managed separately.
 * An _aspect declaration_ declares a _cohesive_ subset of the instance methods
   associated with a single aspect of one or more classes.
 * Each _concrete class_ file defines the implementation of every method
   declared in the class's associated class and instance declarations—which may
   include additional methods declared in various aspect declarations.

⚠️  Usually, a declaration describes one or more aspects of an abstract type.
Therefore, we use an _adjective_ phrase to name each (interface) declaration
occurring in our class-based model.  This is different from the approach often
used within the Go standard library which just adds "er" to the end of a method
name within the interface. In general—though not always—an interface containing
a single method does not make much sense.

Some of the Go language packages contain interfaces that are named using _noun_
phrases. But since an interface generally describes only one aspect of a class,
an _adjective_ phrase seems more appropriate.  These are departures from the
recommended Go
[interface naming conventions](https://go.dev/doc/effective_go#interfaces).

A related "fun fact" about the Go language is that, in spite of the fact that Go
has the concept of an `interface`, under–the–covers Go really deals only with
formal—as in mathematical—sets of method signatures. If two Go interfaces
declare the same set of method signatures, they are interpreted as the same
interface—even if the _semantics_ behind each interface are completely
different.  _It's true!_ Check it out in the Go playground
[here](https://go.dev/play/p/269g98nY2pW).

This is why Go does not provide an _explicit_ way to tell the compiler that a
concrete class implements a specific Go interfaces. The compiler won't tell us
if we have forgotten to implement—in a concrete class—one of the Go interfaces.
The compiler won't notice when a new method signature has been added to an
existing Go interface either.

⚠️  However, there is a nice way to structure our package interfaces such
that the compiler _will_ notice when a method is missing from a concrete class.
Each class constructor method for a concrete class should return an
_interface_ rather than a reference to the concrete class structure.  The
interface—which contains _all_ the required methods—is then used to call methods
on a specific instances of the concrete class.  Class constructors are declared
in the class interface for each class.

This class-based model is used extensively throughout each section of this
coding conventions document.  The coding conventions section of the "sidebar" in
the upper right corner [↗️](#wiki-pages-box) of your screen—or on a phone, at the
bottom of your screen—outlines the structure of the class-based model and gives
you access to the major sections of this document.

### Words to Live By
To set the stage, we share some maxims that we think are valuable when it comes
to writing good, secure, maintainable code.

> "Say what you mean, and mean what you say."

Since code clarity is important—we name each major Go concept consistently using
a different part of speech:
 * Type and constant names are always _noun_ phrases that identify something.
 * Interface names are always _adjective_ phrases that describe something.
 * Method and function names are (_almost_)<sup>*</sup> always _verb_ phrases
   that do something.

The [Go naming guidelines](https://go.dev/doc/effective_go#names) are less
strict than this but the added clarity of our naming conventions makes it worth
the effort.

> "Avoid global variables—anyone can mess with them at any time."

This one seems obvious—just use global constants instead, right?  After all,
global constants are generally safe, both from a security perspective and from
a threading perspective.  Unfortunately, the Go language only allows intrinsic
Go data types (e.g. `int`, `float64`, `string`, etc.) to be marked as constant.
We need to be able to make a reference to _any_ type of value immutable.

⚠️  Fortunately, there is a proven work-around for this problem.  We can do the
following:
1. Define a private class variable that holds the desired constant value.
1. Then define a public class method that returns a reference to the value via
   a read-only abstract interface.

Calling a method to retrieve a constant is therefore safe and secure—but still
very efficient—since the compiler should optimize the code by directly
returning a reference to the private variable hidden behind the read-only
interface.

<sup>*</sup> _Note that a method that returns the value of a constant is given
the name of the constant—which is a noun phrase rather than a verb phrase.
Also, some class functions like `Average`, `Xor`, etc., that return the result
of a calculation are given the name of the calculation—which is also a noun
phrase._

When designing your code:

> "Aim for a _Goldilocks_ level of abstraction."

At the beginning of a coding project we often bounce around between really
low-level abstractions and really high-level ones.  Over time we settle on
something in between.  Finding that middle ground takes practice—and even
then—we must still look at all of our abstractions to make sure they are all
at about the same level.

A good example of mismatched levels of abstraction is using a `string` to
represent the mailing address as part of a customer class.  All mailing addresses
are strings but not all strings are mailing addresses.

Another famous example comes from the collection classes provided in the original
version of the Java programming language.  It claimed that a _stack_ was a
_vector_ even though the two concepts have completely different interfaces and
are really two different levels of abstraction.

A _list_ and a _stack_ would both be at about the same level of abstraction, but
again a list is not a stack and a stack is not a list.  They are two separate
collection abstractions.  The confusion between interface inheritance and
implementation inheritance is likely the
[main reason](https://en.wikipedia.org/wiki/Composition_over_inheritance) that
object-oriented programming has fallen out of favor.

And probably the most important maxim around writing good code is the following:

> "Concrete classes should only depend on abstract declarations, not the other way around."

⚠️  This cannot be overstated.  When nothing depends on a concrete class we are
free to change its implementation without affecting any other code.  As long as
the new implementation still provides the semantics declared by its abstract
interfaces, none of the other code modules that use the concrete class should
break.

Obviously, at some point things need to depend on intrinsic Go data types.  But
these do qualify as abstract declarations since the Go language specification
nails down their exact semantics and is—in general—not allowed to change those
semantics.

To some extent, the Go language also helps enforce this maxim by not allowing
_circular_ dependencies between packages.  It is still all too easy to declare
an abstraction that depends on a concrete class, though.  So we must be very
diligent in carefully checking our package abstractions for any dependencies on
concrete classes.

Finally:

> "Don't spend time writing code that can be automatically generated."

An awful lot of code is really boilerplate code that we spend time copying from
somewhere and pasting into our own code.  Many copy-paste errors occur during
this process.  It is better to generate as much code as possible based on an
abstract description of the desired classes for our package—combined with code
templates that meet our coding standards.  We provide this type of code
generation as a companion to these coding guidelines.

### Class-Based Approach
These maxims—along with many years of development experience—have led us to
define higher-level concepts that follow a more traditional,
non-object-oriented, class-based approach to Go code development.

⚠️  The Go language supports only very weak inheritance and polymorphism, and
since—as mentioned above—many developers abuse object-oriented programming by
using implementation inheritance, we opted not to include inheritance—of any
kind—in our class-based model.  Instead, we rely on _delegation_ through
_interfaces_ to handle the cases where a developer might be tempted to use
inheritance.  Some people refer to this model as an "object-based model" but
since our model is centered around the concept of classes we still prefer to
call it a "class-based model".

With a class-based approach, each _class_ represents a type of object, and
_instances_ of the class are all objects of that type.  A _method_ is a
function that operates on _either_ a class, or a single instance of a class.
Both classes and instances of classes are accessed by reference through abstract
interfaces.  These interfaces are declared in a `package_api.go` file located in
the package directory for the classes and are exported by that package.  Since
a package only exports abstract interfaces, one package cannot depend on any
concrete classes from another package.

⚠️  A Go module consists of a set of packages—each in its own subdirectory.  We
add a `module_api.go` file to the root directory which "promotes" the
package-level exported interfaces to the module-level.  The `module_api.go` file
is designed with the users of the module in mind.  The package structure within
a module is designed with the maintainers of the module in mind.

The higher-level concepts for our class-based approach are organized within a
typical Go module as follows:
 * `/module_api.go`
   * Type Aliases
   * Class Accessors
   * Global Functions
 * `/<package>/package_api.go`
   * Type Declarations
   * Functional<sup>*</sup> Declarations
   * Class Declarations
   * Instance Declarations
   * Aspect Declarations
 * `/<package>/<Class>.go`
   * Class Interface
   * Instance Interface
   * Protected Interface

<sup>*</sup>We define a _functional_ as a function signature declared as a type.

Here is what the directory structure might look like for a typical Go module
using this approach:
```
├── module_api.go
├── module_test.go
├── agent
│   ├── package_api.go
│   ├── package_test.go
│   ├── Collator.go
│   ├── Inspector.go
│   ├── Iterator.go
│   └── Sorter.go
├── collection
│   ├── package_api.go
│   ├── package_test.go
│   ├── Association.go
│   ├── Catalog.go
│   ├── List.go
│   ├── Queue.go
│   ├── Set.go
│   └── Stack.go
├── go.mod
└── go.sum
```
There is a `module_api.go` file—and its associated unit test file—at the root of
the Go module directory structure, followed by a separate subdirectory for each
package contained in the module.

Within each package directory there is a `package_api.go` class model file—and
its associated unit test file—followed by a `<Class>.go` file for each concrete
class defined in the package.

The names of the model and package files—and associated unit test files—are
capitalized so that they appear first in a directory listings.

### Code Generation
⚠️  As mentioned above, most of these files can be automatically generated—during
the development process—in compliance with our class-based model coding
conventions.  The high-level process is as follows:
1. Create a new Go module directory with initial version `v2/` and subdirectories
   for each of the packages contained in that module.
1. Generate the `go.mod` file in the `v2/` directory.
1. For each package create a `package_api.go` file in the package directory
   containing the following declarations for the class model:
   * type declarations
   * functional declarations
   * class declarations
   * instance declarations
   * aspect declaration
1. Generate the `module_api.go` file in the `v2/` directory based on the
   `package_api.go` files in each subdirectory.
1. Add a description of the module—and any global functions that use the
   declarations in the packages—to the newly generated `module_api.go` file.
1. Generate the concrete class files for each abstract class defined in the
   `package_api.go` file within each package subdirectory.
1. Add in class constant and instance attribute initializations, and provide
   method implementations for any method skeletons marked with "TBD".

For a detailed look at the code generation capabilities click
[here](https://github.com/craterdog/go-development-tools/wiki).

We now take a look—in much more detail—at each concept that makes up our
class-based approach starting with the Go modules themselves.

## Modules
A module is the most coarse grained concept in Go. It is maintained as a unit
in a source code repository like `https://github.com/craterdog/go-class-model`.

In fact, the above link refers to the source code repository for the Go class
model project itself.  We will use code from the
[/module_api.go](https://raw.githubusercontent.com/craterdog/go-class-model/refs/heads/main/v8/module_api.go)
file for this repository as examples while discussing how Go modules fit into
our Go class model approach.

The Go class model project contains the two packages that are referenced by the
`module_api.go` file:
 * [/ast/package_api.go](https://raw.githubusercontent.com/craterdog/go-class-model/refs/heads/main/v8/ast/package_api.go)
   declares the structural classes representing the _abstract syntax tree_ (AST)
   for class models defined in a `package_api.go` file.
 * [/grammar/package_api.go](https://raw.githubusercontent.com/craterdog/go-class-model/refs/heads/main/v8/grammar/package_api.go)
   declares the agent classes allowing class models defined in a `package_api.go`
   file to be parsed, validated and reformatted in a canonical way.

Each `package_api.go` file declares the classes that are exported by that
package and may help add context for you when viewing the examples from the
`module_api.go` file.

### Module Names
The module name will be the same as the name of the project in the source code
repository.  We prefix each module name with the programming language used in
the project, for example: `go-class-model`.  There is no real benefit to using
terse module names so make sure the name is informative.

When importing a module into a program we include a three character alias for
that module to make it easier to reference in the code:
```go
import (
	mod "github.com/craterdog/go-class-model/v8"
)
```

### Version Numbers
Each Go module is _released_ for general consumption as a single unit.  A
release is assigned a unique version string when it is released.  At any one
time there may be multiple versions of a module available for use (i.e.
"v2.0.0", "v2.3.1", "v3.1.0" etc.).

The rules for the
[versioning of Go modules](https://go.dev/ref/mod#major-version-suffixes)
is—more than a little—confusing. The files for the "first" version of a module
must be in the module's root directory. Those files will either be considered
version "v1" or "v0" depending on whether or not the release is stable.

For versions of modules "v2.0.0" and greater, a separate subdirectory for each
major version (e.g. `v2/`) is required under the module's root directory.  The
result is that we end up with obsolete files in the root directory, with the
latest versions in their own subdirectories.  Someone looking at the project for
the first time will see the _obsolete_ files first—which make no sense at all. 

This amount of clutter in the project root directory is not acceptable. The
folks at Google™ must—at this point—be rather 😔 with themselves by this design.
It would have made some sense if "v1" could have its own subdirectory and the
"v0" files removed after "v1" was released but alas... Nevertheless, we must
work around this problem.

⚠️  We have chosen to consider the first version (v1)—residing in the root
directory of a module—experimental and _never_ release it.  Then—once the module
is deemed ready for release—the code is moved into a new `v2/` directory and the
module is released as the first stable version "v2.0.0".

This provides a us with a consistent directory structure across all versions
and—at the same time—eliminates the clutter in the root directory.  So a typical
project directory structure might look like this:
```
└── go-example-module/
    ├── LICENSE
    ├── README.md
    ├── v2/
    ├── v3/
    ├── v4/
    └── ...
```
Nice and clean!

⚠️  Note—that to be pragmatic—it really only makes sense to maintain two major
versions of a module at any given time: the latest version—which is actively
being worked on—and the previous version—which has been _deprecated_ and is in
"bug fix only" mode.

### Module API
As stated above, we capture the _application programming interface_ (API) for a 
Go module in the `module_api.go` file residing at the top level of a version
directory within the Go module structure.  Extending our example project
structure above we might see:
```
└── go-example-module/
    ├── LICENSE
    ├── README.md
    ├── v4/
    │   ├── module_api.go
    │   ├── module_test.go
    │   └── ...
    └── v5/
        ├── module_api.go
        ├── module_test.go
        └── ...
```
The `module_api.go` file contains the promoted type declarations from the
contained packages, class constructor functions for the classes declared in
those packages, and any additional global functions that use the class
declarations.  The `module_test.go` file contains the unit tests for the
exported module API.

Here is a simple example of the structure of a `module_api.go` file:
```go
/*
................................................................................
.    Copyright (c) 2009-2025 Crater Dog Technologies.  All Rights Reserved.    .
................................................................................
.  DO NOT ALTER OR REMOVE COPYRIGHT NOTICES OR THIS FILE HEADER.               .
.                                                                              .
.  This code is free software; you can redistribute it and/or modify it under  .
.  the terms of The MIT License (MIT), as published by the Open Source         .
.  Initiative. (See https://opensource.org/license/MIT)                        .
................................................................................
*/

/*
┌────────────────────────────────── WARNING ───────────────────────────────────┐
│            This "module_api.go" file was automatically generated.            │
│      Updates to any part of this file—other than the Module Description      │
│             and the Global Functions sections may be overwritten.            │
└──────────────────────────────────────────────────────────────────────────────┘

Package "module" declares type aliases for the commonly used types declared in
the packages contained in this module.  It also provides constructors for each
commonly used class that is exported by the module.  Each constructor delegates
the actual construction process to its corresponding concrete class declared in
the corresponding package contained within this module.

For detailed documentation on this entire module refer to the wiki:
  - https://github.com/craterdog/go-class-model/wiki
*/
package module

import (
	...
)

// TYPE ALIASES
...

// CLASS ACCESSORS
...

// GLOBAL FUNCTIONS
...
```
Notice that the `module_api.go` file actually declares a top-level package
called `module` that contains the exported module-level declarations.

### Package Promotions
Importing multiple packages from the same module into a Go file often requires
multiple import statements—each with the same module path but with different
package names, for example:
```go
import (
	ast "github.com/craterdog/go-class-model/v8/ast"
	gra "github.com/craterdog/go-class-model/v8/grammar"
)
```
Our `module_api.go` file promotes the type declarations and class constructors
exported from each package to the module-level.  Then a single import of the
module path will suffice:
```go
import (
	mod "github.com/craterdog/go-class-model/v8"
)
```
The next few sections describe how package promotion works.

#### Type Aliases
All (non-generic) type declarations from each of the packages contained in a
module can be aliased by the `module_api.go` file so that they are exported at
the module-level.  Here is an example of some type aliases promoted in our
example `module_api.go` file:
```go
// TYPE ALIASES

// Ast

type (
	AbstractionClassLike          = ast.AbstractionClassLike
	AdditionalArgumentClassLike   = ast.AdditionalArgumentClassLike
	AdditionalConstraintClassLike = ast.AdditionalConstraintClassLike
	...
)

// Grammar

type (
	TokenType = gra.TokenType
)

const (
	ErrorToken   = gra.ErrorToken
	CommentToken = gra.CommentToken
	...
)

type (
	FormatterClassLike = gra.FormatterClassLike
	ParserClassLike    = gra.ParserClassLike
	ScannerClassLike   = gra.ScannerClassLike
	TokenClassLike     = gra.TokenClassLike
	...
)

```
These aliases reference their corresponding types in the `ast` and `grammar`
packages for the module.  It is important to remember that a type alias is just
a renaming of the package type.  It does _not_ declare a new type.  So the type
alias can be used anywhere the aliased type could have been used.

⚠️  Note that Go's type aliasing implementation before Go version 1.24 did not
handle _generic_ types as true _name_ aliasing.  This has been fixed in Go 1.24,
so that version of Go (or later) must be used for modules that define generic
types.

Also as an aside, type aliasing is only recommended by the Go development team
for migrating code in a graceful manner and not as a general practice.  However,
declaring type aliases in our `module_api.go` file—that can be used anywhere in
our code where the aliased type can be used—is exactly what we want when we are
"promoting" a package-level type to a module-level type.

#### Class Accessors
Our class based model uses the
[GoF Singleton Pattern](https://en.wikipedia.org/wiki/Singleton_pattern) to
define a single _class object_ for each type of abstract class defined in a
package.  Access to this class object is provided by an accessor function which
returns a reference to the single class object, for example:
```go
import (
	mod "github.com/craterdog/go-class-model/v8"
)

var class = mod.FormatterClass()
```

The actual constructors for a class defined in a package are methods which
then operate on this single class object:
```go
var formatter = class.Formatter()
```
A single class may have multiple constructor methods taking different arguments.

⚠️  To make the concrete classes easier to instantiate we define a module-level
constructor function—for each concrete class constructor—in the `module_api.go`
file.  Each constructor function delegates the construction process to the
actual concrete class constructor defined in a package.  Here is how this is
done in our `go-class-model/v8/module_api.go` file:
```go
import (
	gra "github.com/craterdog/go-class-model/v8/grammar"
)
...

// CLASS ACCESSORS

// Ast
...

// Grammar

func FormatterClass() FormatterClassLike {
	return gra.FormatterClass()
}

func Formatter() FormatterLike {
	return FormatterClass().Formatter()
}

...
```
This class constructor pattern handles the correct number of arguments being
passed in and is a function rather than a method which makes calling it simpler,
for example, to create a new Token object:
```go
import (
	mod "github.com/craterdog/go-class-model/v8"
)

// Define the arguments.
var line uint = 17
var position uint = 23
var type_ = mod.CommentToken
var value = "/* Hello World! */"

// Call the constructor.
var token = mod.Token(line, position, type_, value)
```
⚠️  Notice that in this example, since `type` is a Go keyword, we append an
underscore to the parameter name.  We use this approach consistently for any
identifiers that conflict with Go keywords.  The code generation capabilities
handle this case for you automatically.

#### Global Functions
A `module_api.go` file may also define some global functions that "up-level"
some of the functionality implemented in the packages.  Here are a couple
examples from our example `go-class-model/v8/module_api.go` file:
```go
// GLOBAL FUNCTIONS

func FormatModel(
	model ModelLike,
) string {
	var formatter = Formatter()
	return formatter.FormatModel(model)
}

func ParseSource(
	source string,
) ModelLike {
	var parser = Parser()
	return parser.ParseSource(source)
}
```
In each case, an _instance_ of the class is created using the class constructor
function defined earlier in the `module_api.go` file, and then a method is
called on that instance.

⚠️  Since global functions tend to be custom made for a specific purpose, they
cannot be automatically generated.  Therefore, as part of the re-generation
process any existing global function definitions are preserved.

## Packages
A Go module contains one or more packages with each package residing in its
own subdirectory.  Dependencies on other packages within the same Go module are
done directly by appending the package name to the module path in the `import`
statement:
```go
import (
	gra "github.com/craterdog/go-class-model/v8/grammar"
)
```
In this example, the module name is "github.com/craterdog/go-class-model/v8" and
the package name is "grammar".  The short-hand notation for referencing this
package in the code is "gra", for example:
```go
var formatter gra.FormatterLike
```
In this example, we use the shorthand "gra." prefix to reference the class
type.

### Package Names
The [Go best practices](https://go.dev/doc/effective_go#package-names)
suggest that we keep package names short so that they are easy to reference in
our code.  The problem is that the resulting import section can be rather
cryptic:
```go
import (
	"bufio"
	"comp"
	"expvar"
	"fmt"
	"os"
	"strconv"
)
```

⚠️  Instead, we recommend longer, descriptive package names and assign to each a
short _three_ character alias—usually the first three letters of one of
the words in the package name and excluding the version suffix.  This makes
package references in the code terse—but still recognizable—while making the
import section informative.  Here is an example:
```go
import (
	fmt "fmt"
	fra "github.com/craterdog/go-collection-framework/v8"
	mod "github.com/craterdog/go-class-model/v8"
	osx "os"
	str "strings"
)
```
Notice that for consistency, we even use this convention for package names that
are only three characters long (or less) like "fmt" and "os".  This import
naming convention allows the actual package that is imported to be changed—as
when new versions of the package are are released over time—without having to
update each place in the code that references it.

### Package API
The code within a Go module depends on other Go packages. Anything named with
an uppercase identifier is _automatically_ exported from a package. This means
that it is very important to know what our package is exporting and make sure
that no private variables or functions are accidentally exported—since this can
cause possible security and threading issues.

⚠️  To make the exports easier to track, we create within each package directory
a file named `package_api.go` that documents the purpose of the package and
declares its _application programming interface_ (API).  For example:
```go
/*
................................................................................
.    Copyright (c) 2009-2025 Crater Dog Technologies.  All Rights Reserved.    .
................................................................................
.  DO NOT ALTER OR REMOVE COPYRIGHT NOTICES OR THIS FILE HEADER.               .
.                                                                              .
.  This code is free software; you can redistribute it and/or modify it under  .
.  the terms of The MIT License (MIT), as published by the Open Source         .
.  Initiative. (See https://opensource.org/license/MIT)                        .
................................................................................
*/

/*
┌────────────────────────────────── WARNING ───────────────────────────────────┐
│            This "package_api.go" file was automatically generated.           │
│                     Any updates to it may be overwritten.                    │
└──────────────────────────────────────────────────────────────────────────────┘

Package "grammar" provides the following grammar classes that operate on the
abstract syntax tree (AST) for this module:
  - Token captures the attributes associated with a parsed token.
  - Scanner is used to scan the source byte stream and recognize matching tokens.
  - Parser is used to process the token stream and generate the AST.
  - Validator is used to validate the semantics associated with an AST.
  - Formatter is used to format an AST back into a canonical version of its source.
  - Visitor walks the AST and calls processor methods for each node in the tree.
  - Processor provides empty processor methods to be inherited by the processors.

For detailed documentation on this package refer to the wiki:
  - https://github.com/craterdog/go-class-model/wiki

This package follows the Crater Dog Technologies™ Go Coding Conventions located
here:
  - https://github.com/craterdog/go-development-tools/wiki/Coding-Conventions

Additional concrete implementations of the classes declared by this package can
be developed and used seamlessly since the interface declarations only depend on
other interfaces and intrinsic types—and the class implementations only depend
on interfaces, not on each other.
*/
package grammar

import (
	ast "github.com/craterdog/go-class-model/v8/ast"
	...
)

// TYPE DECLARATIONS
...

// FUNCTIONAL DECLARATIONS
...

// CLASS DECLARATIONS
...

// INSTANCE DECLARATIONS
...

// ASPECT DECLARATIONS
...
```
Within each major section (...) of the `package_api.go` file the type and
interface declarations should be alphabetized to make them easier to find.  We
will cover each of the major sections—in great detail—in subsequent sections of
this document.

Since the `package_api.go` file declares the API for a package, when something
changes in the API for one or more of the packages in a module—the version
number of the _module_ should be updated as follows:
 * _Major Version_ - When any of the existing exported declarations change or
   are removed, the major version should be incremented
   (e.g. `v2.3.4` -> `v3.0.0`) since it is no longer _backward compatible_ with
   previous versions.
 * _Minor Version_ - When any new declarations are added to a package, the
   minor version should be incremented (e.g. `v2.3.4` -> `v2.4.0`) to show that
   there is _new_ functionality in the module.
 * _Micro Version_ - When no changes were made to the `package_api.go` file—only
   to the class implementations to fix bugs or make them more efficient—the
   micro version should be incremented (e.g. `v2.3.4` -> `v2.3.5`).

### Code Examples
The rest of this document describes packages and classes in greater detail.
We illustrate these concepts by showing code from an example package which
consists of the following files:
 * [package_api.go](https://raw.githubusercontent.com/wiki/craterdog/go-development-tools/example/package_api.go) - 
   The class model for the example package.
 * [Angle.go](https://raw.githubusercontent.com/wiki/craterdog/go-development-tools/example/Angle.go) - 
   A concrete class that constrains the intrinsic Go `float64` data type.
 * [Array.go](https://raw.githubusercontent.com/wiki/craterdog/go-development-tools/example/Array.go) - 
   A generic concrete class that constrains the intrinsic Go `[]any` data type.
 * [Association.go](https://raw.githubusercontent.com/wiki/craterdog/go-development-tools/example/Association.go) - 
   A generic concrete class that encapsulates a key-value pair as attributes.
 * [Catalog.go](https://raw.githubusercontent.com/wiki/craterdog/go-development-tools/example/Catalog.go) - 
   A generic concrete class that encapsulates an _ordered_ map-like catalog of
   key-value pairs.

Each of the bullets above is a link to the complete example code for the package
or class.

### Simple Types
The Go language allows us to _constrain_ its intrinsic types to make them more
specific to an application needs.  The constrained types may include _generics_
as well.  A Go variable that has a constrained type can only be assigned a value
with the same constrained type.  However, a constrained type may be converted to
its intrinsic type and vice versa.

#### Type Declarations
An intrinsic Go data type (`int`, `[]byte`, `string`, etc.) may be constrained
for use in the method signatures declared subsequently in the package
interfaces.  Here are a couple quick examples:
```go
// TYPE DECLARATIONS

/*
Identifier is a constrained type representing a generic identifier that can be
used to label things.  An Identifier cannot contain any whitespace and should
match the following regular expression: [a-zA-Z][a-zA-Z0-9]*
*/
type Identifier string

/*
Ordinal is a constrained type representing an ordinal number in the range
[1..∞).  The value 0 is used to represent infinity.
*/
type Ordinal uint64
```
The constrained types are still intrinsic Go data types and can be used anywhere
the base data type can be used in Go code.  For example:
```go
// Try out identifiers.
var identifier Identifier = "Gopher"
var language = identifier[0:2]

// Try out ordinals.
var ordinal Ordinal = 5
var six = ordinal + 1

fmt.Printf("%v %v %v\n", language, identifier, six)
// Go Gopher 6
```
A constrained type may also be used as an _enumerated type_.  The constrained type
specifies the type of each value in the enumerated type.  Our example `Array`
class depends on an enumerated type `Rank` for sorting its values:
```go
// TYPE DECLARATIONS

/*
Rank is a constrained type representing the possible relative ranking of two
values.
*/
type Rank uint8

const (
	LesserRank Rank = iota
	EqualRank
	GreaterRank
)
```
In this example, the `Rank` type is an enumerated type with the values listed
in the `const` statement as its possible values.  Using the `iota` keyword with
a numeric enumerated type allows the values to be automatically initialized
starting with `0`.

⚠️  Note that since constrained types are still intrinsic Go data types—we cannot
define a constructor for them that constrains the possible values for these
types.  For example, there is no way to automatically enforce the regular
expression constraint on the `Identifier` type.  To do this we need to declare a
_class_ that constrains the intrinsic Go data type.

#### Functional Declarations
The _signature_ of a function may also be used as a type—called a "functional
type"—in a package declaration.  This makes it easy to pass different
implementations of a function as arguments to other functions.  And just like
all Go types are named using a _noun_ phrase, functional type declaration names
end with the word "Function" to turn them into a noun phrase.

Here is an example of a functional type declaration used by our `Array[V]` class
example for sorting its values:
```go
// FUNCTIONAL DECLARATIONS

/*
RankingFunction[V any] is a functional type that declares the signature for any
function that can determine the relative ranking of two values.
*/
type RankingFunction[V any] func(
	first V,
	second V,
) Rank
```
This functional type returns a result with the enumerated type `Rank` declared
earlier.  It is another example of how generics can be integrated into a type
declaration.  Note that each time we use this type in another type declaration
we must _bind_ an actual type to the generic type `V`.

### Interface Types
In addition to the _simple_ types declared in the `package_api.go` file, we can also
abstract out a package's class-based design into a set of class, instance and
aspect _interface_ declarations.  We are then free to the develop concrete
classes that implement these interfaces.

The Go language allows us to declare a new `interface` type that specifies a
cohesive set of method signatures that must be implemented by the class methods
or instance methods of each concrete type that supports that interface.  Since
each interface describes only one aspect of a class each interface is named
using an _adjective_ phrase.

#### Class Declarations
⚠️  The Go language does not provide a scoping mechanism at the type—or even the
file—level.  We fill this gap by creating an abstract class interface for each
class that declares the _constructors_, _constants_ and _functions_ that must be
supported by each concrete class that implements the class interface.  Here is
what the class interface for our `Angle` class looks like:
```go
// CLASS DECLARATIONS

/*
AngleClassLike is a class interface that declares the complete set of class
constructors, constants and functions that must be supported by each concrete
angle-like class.

An angle-like class provides the functionality required by the concept of a
mathematical angle.

The following class functions are supported:

Sine() returns the mathematical ratio of y/r for the angle.

Cosine() returns the mathematical ratio of x/r for the angle.

Tangent() returns the mathematical ratio of y/x for the angle.
*/
type AngleClassLike interface {
	// Constructor Methods
	Angle(
		intrinsic float64,
	) AngleLike
	AngleFromString(
		value string,
	) AngleLike

	// Constant Methods
	Pi() AngleLike
	Tau() AngleLike

	// Function Methods
	Sine(
		angle AngleLike,
	) float64
	Cosine(
		angle AngleLike,
	) float64
	Tangent(
		angle AngleLike,
	) float64
}
```
⚠️  Note that a class interface name ends in "ClassLike" to turn the name into an
_adjective_ phrase.  This convention makes it easy to identify as a _class_
interface rather than an instance interface for a class.

Also note that all three method types (i.e. constructors, constants, and
functions) are declared as methods on the class itself—not on instances of the
class.  Class methods are similar to the concept of _static_ methods in other,
object-oriented, languages.

⚠️  A quick note on the naming of constructor methods.  Each constructor name
begins with its class name since that is what it is constructing.  The class
name may be followed by qualifiers that provide additional context about the
arguments that are passed into the constructor.  The name of each constructor
should match one of the following patterns:
 * `<Class>(<arguments>)` - The arguments are the required attributes.
   * `Formatter()`
   * `Association(key K, value V)`
 * `<Class>WithCapability(<arguments>)` - The arguments include an optional
   capability.
   * `ArrayWithSize(size Size)`
   * `SorterWithRanker(ranker RankingFunction[V])`
 * `<Class>FromArguments(<arguments>)` - The arguments can be transformed into
   the attributes.
   * `AngleFromString(value string)`
   * `CatalogFromSequence(associations Sequential[AssociationLike[Identifier, V]])`
 * `<Class>FromArgumentsWithCapability(<arguments>)` - This combines the previous
   two patterns.
   * `QueueFromArrayWithCapacity(array []V, capacity Size)`
   * `SetFromSequenceWithRanker(sequence Sequential[V], ranker RankingFunction[V])`

Following these naming guidelines makes the constructors easy to understand and
remember.  It should be fairly rare that a constructor does not fall into one of
these patterns.

And, since constants are "things" as well, they are named using the name of the
constant which is a _noun_ phrases.  Each function may be either a noun phrase
or a verb phrase depending on what it does and what it returns.  The functions
in the `Angle` class example are each named as nouns for the mathematical
concepts they represent.

⚠️  Notice that the method signatures in the `AngleClassLike` interface all refer
to the angle instances using the abstract `AngleLike` interface rather than on a
concrete `Angle` class implementation.  This keeps the interface abstract as
required by our maxims.

The following code demonstrates the use of the class methods for the `Angle`
concrete class which implements the `AngleClassLike` class interface:
```go
// Retrieve the angle class using the class access function.
var class = exa.AngleClass()

// Retrieve the class constants using the class constant methods.
var pi = class.Pi()
var tau = class.Tau()

// Call the class function methods.
var cosineOfTau = class.Cosine(tau)
var piOverTwo = class.Angle(pi.GetIntrinsic() / 2.0)
var sineOfPiOverTwo = class.Sine(piOverTwo)
var piOverThree = class.Angle(pi.GetIntrinsic() / 3.0)
var tangentOfPiOverThree = class.Tangent(piOverThree)
fmt.Printf(
	"cosine of tau: %f, sine of pi/2: %f, tangent of pi/3: %f\n",
	cosineOfTau,
	sineOfPiOverTwo,
	tangentOfPiOverThree,
)

// cosine of tau: 1.000000, sine of pi/2: 1.000000, tangent of pi/3: 1.732051
```

#### Instance Declarations
An instance interface declares the _complete_ set of methods that may be called
on an _instance_ of a concrete class.  This may include the methods declared in
one or more aspect interfaces.  For example, our concrete `Angle` class must
support the `Angular` aspect interface as specified in the `AngleLike` instance
interface:
```go
// INSTANCE DECLARATIONS

/*
AngleLike is an instance interface that declares the complete set of
principal, attribute and aspect methods that must be supported by each
instance of a concrete angle-like class.
*/
type AngleLike interface {
	// Principal Methods
	GetClass() AngleClassLike
	GetIntrinsic() float64
	IsZero() bool

	// Aspect Interfaces
	Angular
}
```
⚠️  Note that—unlike a class interface—an instance interface name ends in just
"Like" to turn the name into an _adjective_ phrase.  Again this makes it easy to
distinguish a class interface from an instance interface.

This example shows the declaration of the standard `GetClass()` method that is
required by every class implementing our class-based approach.  It returns an
_abstract_ reference to the class from which this instance was created.  This
allows a program that is passed an instance of a class to easily access the
instance's abstract class methods—including the constructors, constants and
functions for the class without requiring reflection.

The `Angle` class is a class that _constrains_ the intrinsic `float64` Go data
type.  It, therefore, also declares a `GetIntrinsic()` method that returns the
intrinsic value for an instance of the class.

⚠️  Notice that the `Angle` class implements the `Angular` aspect interface.
This declares that all concrete classes that implement it must define all
methods found in the `Angular` aspect interface as well.  Aspect interfaces will
be discussed in the [next](#aspect-declarations) section of this document.

The following code demonstrates the use of the instance methods for the `Angle`
concrete class which also implements the `AngleLike` class interface:
```go
// Retrieve the angle class using the class access function.
var class = exa.AngleClass()

// Retrieve a class constant using a class method.
var pi = class.Pi()

// Call the principal instance methods on the constant.
var class = pi.GetClass()
var intrinsic = pi.GetIntrinsic()
var isZero = pi.IsZero()
fmt.Printf(
	"class: %T, instrinsic: %f, is zero: %v\n",
	class,
	intrinsic,
	isZero,
)

// class: *example.angleClass_, instrinsic: 3.141593, is zero: false
```
⚠️  Notice that the actual type returned by the `GetClass()` method is the
concrete type `*example.angleClass_` rather than the abstract interface
`AngleClassLike`.  This is because—as mentioned earlier—Go interfaces are
implicit and determined by the methods a class implements rather than declared
explicitly.

Let's take a look at an instance declaration that uses the Go `struct` type to
encapsulate _multiple_ attributes.  An instance interface for a purely
structural class declares mostly attribute access methods.  Here is an example
showing the instance interface declared for our `Association[K, V]` class:
```go
// INSTANCE DECLARATIONS

/*
AssociationLike[K comparable, V any] is an instance interface that declares the
complete set of principal, attribute and aspect methods that must be supported
by each instance of a concrete association-like class.
*/
type AssociationLike[K comparable, V any] interface {
	// Principal Methods
	GetClass() AssociationClassLike[K, V]

	// Attribute Methods
	GetKey() K
	GetValue() V
	SetValue(
		value V,
	)
}
```
This structural instance declaration also includes generics.  It declares the
required `GetClass()` method but since it manages multiple attributes there is
no `GetIntrinsic()` method declared.  Instead, there are "getter" and "setter"
attribute methods declared to manage the access to the attributes for each
instance of the `Association[K, V]` class.  In this case, the `key` attribute
of the association is read-only while the `value` attribute is updatable.

Remember that the `key` and `value` attributes have generic types `K` and `V`
which must be bound to actual types when this instance interface is used.

And finally, an instance interface may be made up of multiple aspect interfaces
along with the methods that declare its principal interface, for example our
`Catalog[V]` class has the following instance interface:
```go
// INSTANCE DECLARATIONS

/*
CatalogLike[V any] is an instance interface that declares the complete set of
principal, attribute and aspect methods that must be supported by each
instance of a concrete catalog-like class.
*/
type CatalogLike[V any] interface {
	// Principal Methods
	GetClass() CatalogClassLike[V]
	SortValues()

	// Aspect Interfaces
	Associative[Identifier, V]
	Sequential[AssociationLike[Identifier, V]]
}
```
In this example the `Sequential[V]` aspect interface is bound to the
`AssociationLike[Identifier, V]` instance interface as its value for type `V`.
This means that this instance interface works for any sequence of
association-like values with a key type of `Identifer`.

⚠️  Observe that if a new method is added to the `CatalogLike[V]` instance
interface, or any of its aspect interfaces, the compiler will generate an error
when compiling any `Catalog[V]` concrete class that fails to implement
the new method.  This is a pretty useful technique!

#### Aspect Declarations
We use the concept of an aspect interface to group together a set of cohesive
instance method declarations that highlight a single aspect of a class.  A well
designed aspect interface conveys this cohesiveness quickly and concisely.
Once again, aspect interfaces are named using an adjective phrase—but without
any suffix.

The aspect interface referred to in our `Angle` class instance declaration above
is defined as follows:
```go
// ASPECT DECLARATIONS

/*
Angular is an aspect interface that declares a set of method signatures that
must be supported by each instance of an angular concrete class.
*/
type Angular interface {
	AsNormalized() AngleLike
	InUnits(
		units Units,
	) float64
	GetParts() (
		x float64,
		y float64,
	)
}
```
The interface declares only a subset of the instance methods required by the
class's full instance interface.  And, as required, this aspect interface
depends exclusively upon abstract interfaces and intrinsic Go data types.
Note the form of the multi-value result for the `GetParts()` method declaration.

Since the `Angle` concrete class implements the `Angular` aspect interface we
can make calls on that instance interface as follows:
```go
// Retrieve the angle class using the class access function.
var class = exa.AngleClass()

// Create an instance of an angle using a class constructor method.
var angle = class.Angle(-1.23)

// Call some instance methods on the angle.
var normalized = angle.AsNormalized()
var degrees = angle.InUnits(exa.Degrees)
var radians = angle.InUnits(exa.Radians)
var x, y = angle.GetParts()
fmt.Printf(
	"normalized: %f, degrees: %f, radians: %f, x: %f, y: %f\n",
	normalized,
	degrees,
	radians,
	x,
	y,
)

// normalized: 4.712389, degrees: -90.000000, radians: -1.570796, x: 0.000000, y: -1.000000
```
This example takes advantage of a `Units` enumerated type declared in the
`package_api.go` file.

Here is a slightly more complex example aspect interface from our
`Catalog[V]` instance interface example:
```go
// ASPECT DECLARATIONS

/*
Sequential[V any] is an aspect interface that declares a set of method
signatures that must be supported by each instance of a sequential concrete
class.
*/
type Sequential[V any] interface {
	IsEmpty() bool
	GetSize() Ordinal
	AsArray() []V
}
```
This example shows how generics can be integrated into an interface declaration.
As with all generic types, each time we use this aspect interface we must bind
an actual type to the generic type `V`.

And one more example of a generic aspect interface from our `Catalog[V]`
example:
```go
// ASPECT DECLARATIONS

/*
Associative[K comparable, V any] declares the set of method signatures that
must be supported by all sequences of key-value associations.
*/
type Associative[K comparable, V any] interface {
	GetKeys() Sequential[K]
	GetValue(
		key K,
	) V
	SetValue(
		key K,
		value V,
	)
}
```
Notice that the generic `Associative[K, V]` aspect interface depends on the
generic `Sequential[V]` aspect interface where the sequential generic value type
`V` is is bound to the associative generic value type `K` in the `GetKeys()`
method signature.  Again, each interface only depends on other abstract types.

This completes our discussion of the three kinds of the abstract interfaces:
 * [Class Declarations](#class-declarations)
 * [Instance Declarations](#instance-declarations)
 * [Aspect Declarations](#aspect-declarations)

## Classes
Thus far, we have only discussed the package abstractions—what classes look like
from the outside.  Now it is time to look at implementing these classes.  The
class model—declared in the package interfaces—is implemented by concrete
classes.  A concrete class defines the full implementation of each function,
structure, and method on a structure that is required to fulfill the class and
instance interfaces declared for the class in the `package_api.go` file.

### Class Names
Classes represent well defined "things", so classes are named using _noun_
phrases.  Each class is exported by the package containing it so a class name
must begin with an _uppercase_ letter.  Each concrete class implementation
should reside in its own file within the package directory with the same name as
the class including the uppercase first letter.

⚠️  Since the constructors for each class are promoted to the module-level, you
should never have the same class name in two different packages _within_ the
same module.  It is fine to have the same class name across _different_ modules,
however.

### Class API
Each concrete class file implements all the methods found it the class and
instance interfaces associated with the class in the `package_api.go` file.  The
following shows the format for a typical concrete class file:
```go
/*
................................................................................
.    Copyright (c) 2009-2025 Crater Dog Technologies.  All Rights Reserved.    .
................................................................................
.  DO NOT ALTER OR REMOVE COPYRIGHT NOTICES OR THIS FILE HEADER.               .
.                                                                              .
.  This code is free software; you can redistribute it and/or modify it under  .
.  the terms of The MIT License (MIT), as published by the Open Source         .
.  Initiative. (See https://opensource.org/license/MIT)                        .
................................................................................
*/

package example

import (
	fmt "fmt"
	...
)

// CLASS INTERFACE

// Access Function
...

// Constructor Methods
...

// Constant Methods
...

// Function Methods
...

// INSTANCE INTERFACE

// Principal Methods
...

// Attribute Methods
...

// An Aspect's Methods
...

// Another Aspect's Methods
...

// PROTECTED INTERFACE

// Private Methods
...

// Instance Structure
...

// Class Structure
...

// Class Reference
...

```
⚠️  Notice that there is _minimal_ documentation in a concrete class file.  All
public documentation should already have been defined in the `package_api.go` file
for the class.  The only additional documentation needed in a class file—besides
the legal notice—is any information about the implementation of a specific
method or structure that the developer needs to know about or keep in mind when
maintaining the code.  That said, it is best to write "self-documenting" code as
much as possible.

### Class Interface
The methods declared in a class interface are implemented as class methods by a
concrete class.  As such, they operate on the class _itself_, rather than on
instances of the class.

#### Access Function
⚠️  A public _access function_ is used by other Go modules that depend on a
concrete class implementation to gain access to that class.  The class itself is
defined using a "protected" (_package private_) structure containing any class
constants and is associated with each class method.  A reference to the
protected structure is returned by the access function—using the public class
interface.

All "protected" class definitions are kept in a separate
[protected interface](#protected-interface) section of the class file discussed
later in this document.

Here is an example of the access function for our example `Angle` class:
```go
// CLASS INTERFACE

// Access Function

func AngleClass() AngleClassLike {
	return angleClass()
}
```
⚠️  In this example `angleClass()` is a protected function that returns a
reference of type `*angleClass_` to the protected class structure.  But since
the access function returns it as an `AngleClassLike` class interface, the
protected structure—which implements the class interface—is protected while
allowing access to the public constructors, constants and functions for the
class.  And, since the interface to the protected structure is read-only, there
are no issues with multi-threaded applications.

The reason for using a protected `angleClass()` function to return a reference
to the class is that the implementations for generic and non-generic classes
differ significantly—as we will see [later](#protected-interface) in this
document.  This moves those differences into the protected interface section of
the document.

Even though the underlying implementations are different, the access function
for a generics based class like our `Catalog[V]` class looks similar:
```go
// CLASS INTERFACE

// Access Function

func CatalogClass[V any]() CatalogClassLike[V] {
	return catalogClass[V]()
}
```
In this case the type of the returned reference is `*catalogClass_[V]`.
Notice that the generic arguments are passed on to the protected function call.

We will now look at each of the different kinds of class methods that operate on
the class target.

#### Constructor Methods
A class method is used to declare one or more constructors for creating new
instances of the class.  This is analogous to the constructors in most
object-oriented languages.  In the `Angle` class we declare the following
constructor methods:
```go
// Constructor Methods

func (c *angleClass_) Angle(
	intrinsic float64,
) AngleLike {
	var angle = angle_(intrinsic)
	return angle
}

func (c *angleClass_) AngleFromString(
	value string,
) AngleLike {
	var angle AngleLike
	switch value {
	case "pi", "π":
		angle = c.pi_
	case "tau", "τ":
		angle = c.tau_
	default:
		var message = fmt.Sprintf(
			"Attempted to construct an angle from an invalid string: %v",
			value,
		)
		panic(message)
	}
	return angle
}
```
⚠️  Every method requires a _target_ on which to operate.  The target for a class
method is the _class itself_ rather than specific instances of a class as with
instance methods.  The signature of each class method will have the form shown
above.  To make it easy to spot the class target in each class method
implementation we use the single character variable "c" (as in "class") for the
name of the class target.  Also, since the class target is a Go structure it is
passed by reference "*" into each class method.

The first constructor in the example casts the `intrinsic` argument to the
protected `angle_` class type which extends the intrinsic `float64` Go data type.
We will go into more detail on the implementation of intrinsic classes later in
the document.

The second constructor simply returns the class constant associated with its
corresponding `string` value.  Each class constant is implemented as a private
attribute on the class structure and is therefore accessible to any class method
via its `(c *angleClass_)` target.

Since our example `Association[K, V]` class is based on a Go structure instead
of an intrinsic Go data type, the constructor method is a little more complex:
```go
// Constructor Methods

func (c *associationClass_[K, V]) Association(
	key K,
	value V,
) AssociationLike[K, V] {
	if uti.IsUndefined(key) {
		panic("The \"key\" attribute is required by this class.")
	}
	if uti.IsUndefined(value) {
		panic("The \"value\" attribute is required by this class.")
	}
	var association = &association_[K, V]{
		// Initialize the instance attributes.
		key_:   key,
		value_: value,
	}
	return association
}
```
⚠️  After each argument to the constructor has been validated, an instance of the
structure is created and its private attributes are initialized using those
arguments.  Notice that the attribute values are initialized using named
arguments so that the order does not matter and any attributes that should
default to their "zero" values can be skipped.

#### Constant Methods
Since the class constants declared in the class structure are private, we need a
way for dependent code modules to access these constant values without being
able to modify them.  We declare a public class method on the protected class
structure for each private class constant.  The `Angle` class declares two of
these as follows:
```go
// Constant Methods

func (c *angleClass_) Pi() AngleLike {
	return c.pi_
}

func (c *angleClass_) Tau() AngleLike {
	return c.tau_
}
```
If you are curious about the `tau` constant, click
[here](https://tauday.com/tau-manifesto).

⚠️  The previous example is not very interesting since the two class constants
are really just constrained `float64` intrinsic Go data values which could have
been modelled as Go `const` values.  But the next example from our `Catalog[V]`
class demonstrates a non-intrinsic class constant:
```go
// Constant Methods

func (c *catalogClass_[V]) Ranker() RankingFunction[AssociationLike[Identifier, V]] {
	return c.ranker_
}
```
The `Ranker()` class constant method returns a reference to the function (aka
the "functional type") that is used for sorting its underlying array of
associations.  This type of constant cannot be declared as a Go `const`.

#### Function Methods
Often we need a library of functions that operate on one or more instances of
a class.  These functions should, therefore, be scoped to the class rather than
to the package.  To achieve this, these class functions are implemented as
methods on the class.  Here is an example of the class function defined for our
example `Array[V]` class:
```go
// Function Methods

func (c *arrayClass_[V]) Merge(
	first ArrayLike[V],
	second ArrayLike[V],
) ArrayLike[V] {
	var array = append(
		first.GetIntrinsic(),
		second.GetIntrinsic()...,
	)
	var merged = array_[V](array)
	return merged
}
```
⚠️  It is important to remember that—even though _instances_ of the concrete
class are passed as arguments to the function methods—the function methods
themselves target the protected _class_ structure rather than the specific
instances of the class.  In general, a function method should not modify the
instance arguments it is passed and should instead return something new based on
the state of those arguments.

Any code module that is dependent upon the `Array[V]` class would utilize
this class function by doing something like this:
```go
// Retrieve the array class using the class access function.
var class = exa.ArrayClass[string]()

// Create a couple instances of arrays using a class constructor method.
var first = class.Array(
	[]string{
		"alpha",
		"beta",
	},
)
var second = class.Array(
	[]string{
		"gamma",
		"delta",
	},
)

// Call the class function method to merge the two arrays into a third array.
var merged = class.Merge(first, second)
fmt.Printf("merged: %q\n", merged)

// merged: ["alpha" "beta" "gamma" "delta"]
```
Notice that the order of the values in the two arrays is preserved in the
resultant array.

### Instance Interface
Now it is time to look at the instances of a concrete class—as opposed to the
concrete class itself.  At run-time many instances of a concrete class may be
created and used.  Each instance maintains its own private set of attribute
values—but all instances share the same set of instance method implementations
corresponding to the methods declared in the instance interface for its abstract
class.

A concrete class encapsulates one or more private attributes in a way that
protects the access to the attributes according to the constraints put on the
concrete class by the instance interface that it implements.  The instance
methods implemented by the concrete class should enforce these constraints.

Since instance methods act on instances of concrete classes they are named using
_verb_ phrases.  This naming convention differs slightly from the Go recommended
[conventions](https://go.dev/doc/effective_go#Getters) but—as mentioned before—
we think that clarity and consistency are more important than brevity.

#### Principal Methods
Any public instance method implemented in a concrete class that doesn't manage
the access to instance attributes, or belong to an aspect interface is called a
_principal_ method.  The principal methods are grouped together in their own
section and must include the `GetClass()` method.

The following example shows the principal method implementations for the `Angle`
concrete class implementation:
```go
// INSTANCE INTERFACE

// Principal Methods

func (v angle_) GetClass() AngleClassLike {
	return angleClass()
}

func (v angle_) GetIntrinsic() float64 {
	return float64(v)
}

func (v angle_) IsZero() bool {
	return v == 0
}
```
⚠️  The signature of each instance method for an intrinsic class will have the
form shown above.  To make it easy to spot the instance value target in each
instance method implementation we use the single character variable "v" (as in
"value") for the name of the instance value target.  Since—in this case—the
instance value target is an intrinsic Go data type it is passed by value (no
"*") into an instance method.

The `GetClass()` instance method is required by all concrete class
implementations and simply returns the result of a call to the protected class
reference function.

Since the `Angle` class is implemented by constraining an intrinsic Go data
type, the `GetIntrinsic()` method is also required.  It performs a type
conversion on the instance value to the intrinsic Go data type and returns it.

The `IsZero()` method is an example of a _question_ method.  A question method
determines whether or not something is true about the state of the instance.
Question methods generally—though not always—begin with a "to-be" verb (i.e. 
"Is", "Am", "Are", "Was", "Were", "Been", "Being") followed by the condition
that is being checked.  Here are some other examples of question method names:

 * `list.IsEmpty() bool`
 * `tasks.AreReady() bool`
 * `process.WasCancelled() bool`
 * `error.BeingHandled() bool`
 * `task.HasFailed() bool`
 * `regexp.MatchesText(text string) bool`

The next example shows the principal instance methods for the concrete class
implementation of the `Array[V]` class:
```go
// INSTANCE INTERFACE

// Principal Methods

func (v array_[V]) GetClass() ArrayClassLike[V] {
	return arrayClass[V]()
}

func (v array_[V]) GetIntrinsic() []V {
	return []V(v)
}

func (v array_[V]) SortValuesWithRanker(
	ranker RankingFunction[V],
) {
	v.sortValues(ranker)
}
```
We again see in the example the `GetClass()` and `GetIntrinsic()` principal
methods required by constrained classes.  But in this case the return type for
each method includes generics.

The `SortValuesWithRanker` method signature depends on the `RankingFunction`
functional type declared earlier in the
[functional declarations](#functional-declarations) section of this document.
This method is an example of an _action_ method.  Each action method performs
some action on the target instance value.  In this case, the action is delegated
to a private action method which uses the ranker function while doing the actual
sorting.

All action methods should be named with a _verb_ phrase denoting the action
being performed.  Here are some additional examples of action method names:
 * `catalog.SetValue(key K, value V)`
 * `stack.RemoveTop() V`
 * `scanner.EmitToken(tokenType TokenType)`

⚠️  If the action being performed involves more than one instance of the concrete
class, it should be implemented as a class function rather than an instance
method.

#### Attribute Methods
The public attribute methods are used to protect the private attributes declared
by a concrete class.  They are grouped together in their own section in the
concrete class definition.  The following example shows the attribute method
implementations for the `Association[K, V]` class:
```go
// Attribute Methods

func (v *association_[K, V]) GetKey() K {
	return v.key_
}

func (v *association_[K, V]) GetValue() V {
	return v.value_
}

func (v *association_[K, V]) SetValue(
	value V,
) {
	if uti.IsUndefined(value) {
		panic("The \"value\" attribute is required by this class.")
	}
	v.value_ = value
}
```
⚠️  The signature of each instance method for a structural class will have the
form shown above.  Again, the target value in an instance method for the
encapsulated structure is named "v", but in this case it is a reference to the
structure so the value target _will_ include the "*".

This example shows the implementations of the "getter" and "setter" methods
declared earlier in this document in the instance interface section.  Getter and
setter methods allow a code module that uses a concrete class to retrieve and
set the attributes on an instance value.

The name of a getter instance method always begins with the word "Get" followed
by the attribute name.  The name of a setter instance method always begins with
the word "Set" followed by the attribute name.

In the example, notice that the `SetValue(value V)` setter method validates the
`value` argument passed into the method before using it to set the associated
private attribute.  This is the recommended practice for all setter methods.

⚠️  Just because a concrete class has a _getter_ method for an attribute doesn't
mean that it should also have a _setter_ method for the same attribute.  Some
attributes are designed to be _read–only_.  A much less common scenario is for
an attribute—like a passphrase—to be _update–only_. In this rare case, there is
only a setter method and no getter method for that attribute.

#### Aspect Methods
A concrete class that implements a specific aspect interface must provide an
implementation for each instance method declared in that aspect interface.  We
group these aspect method implementations together with a separate section for
each aspect.  The section name for each aspect is the aspect name and the aspect
sections should be alphabetized to make it easier to find a specific section.

Our first example shows how the `Angle` concrete class implements the `Angular`
aspect interface:
```go
// Angular Methods

func (v angle_) AsNormalized() AngleLike {
	var class = angleClass()
	var angle = class.normalizeValue(v.GetIntrinsic())
	return angle_(angle)
}

func (v angle_) InUnits(
	units Units,
) float64 {
	var total float64
	var class = angleClass()
	var base = class.Tau().GetIntrinsic()
	switch units {
	case Degrees:
		total = 360.0
	case Radians:
		total = base
	case Gradians:
		total = 400.0
	default:
		panic("Unknown units for an angle.")
	}
	var angle = total * v.GetIntrinsic() / base
	return angle
}

func (v angle_) GetParts() (
	x float64,
	y float64,
) {
	x = mat.Cos(v.GetIntrinsic())
	y = mat.Sin(v.GetIntrinsic())
	return
}
```
⚠️  Notice that the `AsNormalized()` method implementation uses a private
`normalizeValue(value float64)` class method which we will see later in this
document.  Also, since the `GetParts()` method has named multi-value results,
those results are declared implicitly and can be returned automatically.

Our next example shows how the `Array[V]` concrete class implements the
`Sequential[V]` aspect interface:
```go
// Sequential[V] Methods

func (v array_[V]) IsEmpty() bool {
	var array = v.GetIntrinsic()
	return len(array) == 0
}

func (v array_[V]) GetSize() Ordinal {
	var array = v.GetIntrinsic()
	var size = Ordinal(len(array))
	return size
}

func (v array_[V]) AsArray() []V {
	return v.GetIntrinsic()
}
```
The `AsArray()` method is an example of a _transformer_ method.  A transformer
method transforms the state of an instance value into a different type of value.
The name of a transformer method always begins with "As" followed by the desired
type name.

Our last example shows how the `Catalog[V]` concrete class implements the
`Associative[K, V]` aspect interface with the generic `K` type bound to the
`Identifier` type:
```go
// Associative[Identifier, V] Methods

func (v *catalog_[V]) GetKeys() Sequential[Identifier] {
	var size = len(v.keys_)
	var keys = make([]Identifier, size)
	var index int
	for key := range v.keys_ {
		keys[index] = key
		index++
	}
	var class = arrayClass[Identifier]()
	var array = class.Array(keys)
	return array
}

func (v *catalog_[V]) GetValue(
	key Identifier,
) V {
	var value V // Set the return value to its zero value.
	var association, keyExists = v.keys_[key]
	if keyExists {
		// Extract the value.
		value = association.GetValue()
	}
	return value
}

func (v *catalog_[V]) SetValue(
	key Identifier,
	value V,
) {
	var association, keyExists = v.keys_[key]
	if keyExists {
		// Update the value of the existing association in the catalog.
		association.SetValue(value)
	} else {
		// Add the new association to the catalog.
		var class = associationClass[Identifier, V]()
		var association = class.Association(key, value)
		v.keys_[key] = association
		var size = len(v.keys_)
		var associations = make([]AssociationLike[Identifier, V], size)
		copy(associations, v.associations_)
		associations[size-1] = association
		v.associations_ = associations
	}
}
```
⚠️  Note that the `SetValue(key Identifier, value V)` method is not actually
a "setter" method since it is updating one of the key-value pairs managed by
the catalog rather than setting one of its attributes.

### Protected Interface
⚠️  The Go language does not provide a mechanism for limiting the scope of a
declaration to a specific file—only to the package directory containing the
file.  This means that we cannot have any declarations that are _private_ to a
class.  The most we can say is that any declarations beginning with a lowercase
letter are _protected_ declarations.  These declarations are actually visible to
other classes in the same package—but should, in general, not be accessed that
way.

#### Private Methods
Methods, on the other hand, can—for all intents and purposes—be made private.
We can define both private class and private instance methods that are used
by other methods in our concrete class definition.  We place these in their own
subsection of our class file to make it easier to preserve them when a class is
regenerated.

Each private method name must begin with a lowercase letter so that it is not
exported by the package.  Other than its case, a private method follows the same
method naming conventions mentioned earlier in this document.

Our first code example shows a private class method from the example `Angle`
concrete class that captures the algorithm for normalizing the intrinsic value
of an angle.
```go
// PROTECTED INTERFACE

// Private Methods

func (c *angleClass_) normalizeValue(value float64) float64 {
	var tau = c.tau_.GetIntrinsic()
	if value <= -tau || value >= tau {
		// Normalize the value to the range (-τ..τ).
		value = mat.Remainder(value, tau)
	}
	if value == -0 {
		// This is annoying so fix it!
		value = 0
	}
	if value < 0.0 {
		// Normalize the value to the range [0..τ).
		value = value + tau
	}
	return value
}
```
This private _class_ method is used in the implementation of the `Angle`
concrete class's `angle.AsNormalized()` aspect _instance_ method:
```go
func (v angle_) AsNormalized() AngleLike {
	var class = angleClass()
	var angle = class.normalizeValue(v.GetIntrinsic())
	return angle_(angle)
}
```
Since `normalizeValue()` is a _class_ method it could also be used in a class
constructor method to normalize the intrinsic value passed in before setting it:
```go
func (c *angleClass_) Angle(
	intrinsic float64,
) AngleLike {
	intrinsic = c.normalizeValue(intrinsic) // <--- this could be inserted
	var angle = angle_(intrinsic)
	return angle
}
```
Being able to call a class method from either type of method is a nice benefit
of our class-based model.

Our second example is one of the private _instance_ methods defined in the
`Array[V]` class implementation:
```go
// PROTECTED INTERFACE

// Private Methods

// NOTE:
// The sortValues() method along with the mergeArrays() method sort the values
// in the specified Go array in place using an iterative merge sort along with
// the specified ranking function.  The algorithm is documented here:
//   - https://en.wikipedia.org/wiki/Merge_sort#Bottom-up_implementation
//
// This iterative approach saves on memory allocation by swapping between
// two Go arrays of the same size rather than allocating new Go arrays for
// each sub-array.  This results in stable O[nlog(n)] time and O[n] space
// performance.
func (v array_[V]) sortValues(
	ranker RankingFunction[V],
) {
	// Create a buffer Go array.
	var length = len(v)
	var buffer = make([]V, length)
	copy(buffer, v) // Make a copy of the original unsorted Go array.

	// Iterate through sub-array widths of 2, 4, 8, ... length.
	for width := 1; width < length; width *= 2 {

		// Split the buffer Go array into two Go arrays.
		for left := 0; left < length; left += width * 2 {

			// Find the middle (it must be less than length).
			var middle = left + width
			if middle > length {
				middle = length
			}

			// Find the right side (it must be less than length).
			var right = middle + width
			if right > length {
				right = length
			}

			// Sort and merge the sub-arrays.
			v.mergeArrays(
				buffer[left:middle],
				buffer[middle:right],
				v[left:right],
				ranker,
			)
		}

		// Swap the two Go arrays.
		buffer, v = v, buffer
	}

	// Synchronize the two Go arrays.
	copy(v, buffer) // Both Go arrays are now sorted.
}

func (c *arrayClass_[V]) mergeArrays(
	left []V,
	right []V,
	merged []V,
	ranker RankingFunction[V],
) {
	...
}
```
This example shows how to include a comment targeting fellow developers
explaining the algorithm used to implement the sorting of the values.

#### Instance Structure
Unlike a class method target, the target for an instance method is a specific
instance of a concrete class.

There are two possible kinds of instance method targets:
 * A protected variable that is a constrained intrinsic Go data type (`int`,
   `string`, `[]byte`, etc.);
 * Or a reference to a protected Go `struct` containing the managed attributes
   for the instance value.

Here is an example of the first kind of instance value target.  It is the
protected intrinsic type declaration that is used for each instance of our
`Angle` concrete class:
```go
// Instance Structure

type angle_ float64
```
This type acts like a single instance attribute that is extended into a concrete
class by adding instance methods that implement an instance interface while
preserving its intrinsic Go data type compatibility with the built-in operations
for the Go language.

Next we show an example of the second kind of instance target.  A protected Go
`struct` type declaration is used to define each instance of our
`Association[K, V]` concrete class:
```go
// Instance Structure

type association_[K comparable, V any] struct {
	// Declare the instance attributes.
	key_   K
	value_ V
}
```
The instance attributes are declared as part of this structure.  As always, the
generic types `K` and `V` must be bound to actual types each time the instance
structure type is used.

#### Class Structure
Regardless of whether a class type is intrinsic or structured, its class method
target is always a Go `struct`.  So the only difference that shows up at the
class structure level is whether or not it uses generics.

Our `Angle` class example does _not_ use generics and has the following class
structure:
```go
// Class Structure

type angleClass_ struct {
	// Declare the class constants.
	pi_  AngleLike
	tau_ AngleLike
}
```

The `Catalog[V]` class example—on the other hand—does use generics:
```go
// Class Structure

type catalogClass_[V any] struct {
	// Declare the class constants.
	ranker_ RankingFunction[AssociationLike[Identifier, V]]
}
```
In either case, the class structure is just defined as a Go `struct` with any
class constants declared.

#### Class Reference
We have seen [earlier](#principal-methods) in this document that the
implementation of the class access function and the `GetClass()` instance method
always delegates to a protected function that returns a reference to the class
object.  Now it is time to take a look at the possible implementations of that
protected function.

The first example is from our `Angle` class with the protected `angleClass()`
function as follows:
```go
// Class Reference

func angleClass() *angleClass_ {
	return angleClassReference_
}

var angleClassReference_ = &angleClass_{
	// Initialize the class constants.
	pi_:  angle_(mat.Pi),
	tau_: angle_(2.0 * mat.Pi),
}
```
The `angleClass()` function simply returns a reference to the protected,
shared class structure containing the initialized class constants.

But what about a class that uses generics?  There needs to be a different shared
class structure for _each_ possible binding of actual types to the generic types
for the class.  The second example shows how we accomplish this for the
`Catalog[V]` class structure:
```go
// Class Reference

var catalogMap_ = map[string]any{}
var catalogMutex_ syn.Mutex

func catalogClass[V any]() *catalogClass_[V] {
	// Generate the name of the bound class type.
	var class *catalogClass_[V]
	var name = fmt.Sprintf("%T", class)

	// Check for an existing bound class type.
	catalogMutex_.Lock()
	var value = catalogMap_[name]
	switch actual := value.(type) {
	case *catalogClass_[V]:
		// This bound class type already exists.
		class = actual
	default:
		// Add a new bound class type.
		class = &catalogClass_[V]{
			// Initialize the class constants.
			ranker_: func(
				first AssociationLike[Identifier, V],
				second AssociationLike[Identifier, V],
			) Rank {
				var firstIdentifier = first.GetKey()
				var secondIdentifier = second.GetKey()
				switch {
				case firstIdentifier < secondIdentifier:
					return LesserRank
				case firstIdentifier > secondIdentifier:
					return GreaterRank
				default:
					return EqualRank
				}
			},
		}
		catalogMap_[name] = class
	}
	catalogMutex_.Unlock()

	// Return a reference to the bound class type.
	return class
}
```
⚠️  Notice that this code is considerably more complex than the `Angle` example.
The creation and initialization of the reference to the protected structure must
happen in the protected class function rather than in the reference declaration.
This is due to the fact that the parameter type for `V` is not known until the
class reference function is called.

⚠️  A protected Go `map` variable is used to map the specific bound class names
to the single references for each bound class.  Since this `map` is a global
variable that gets updated with new mappings over time, it must be protected by
a _mutex_ to avoid multi-threading issues.  If not, the following error will
occur periodically: `fatal error: concurrent map read and map write`

The class reference function completely hides this complexity from any module
that is using it.  For example, to use both the `Angle` concrete class and the
`Catalog[V]` concrete class we do the following:
```go
// Retrieve references to the concrete classes.
var angleClass = exa.AngleClass()
var catalogClass = exa.CatalogClass[int]()
```
The only difference in these calls is that for the catalog we must specify its
actual value type.

## Summary
We have reached the end of our Go class-based development journey.  To the
simple and efficient lower-level Go language concepts we have added our own
higher-level, class-based model with specific idioms and naming conventions.
To make things easier still—we added code generation to jump-start our Go
projects.

The resulting concepts from the class-based model are neatly grouped into three
exported namespaces:
 * [Modules](#modules)
   * [Type Aliases](#type-aliases)
   * [Class Accessors](#class-accessors)
   * [Global Functions](#global-functions)
 * [Packages](#packages)
   * [Type Declarations](#type-declarations)
   * [Functional Declarations](#functional-declarations)
   * [Class Declarations](#class-declarations)
   * [Instance Declarations](#instance-declarations)
   * [Aspect Declarations](#aspect-declarations)
 * [Classes](#classes)
   * [Class Interface](#class-interface)
   * [Instance Interface](#instance-interface)
   * [Protected Interface](#protected-interface)

We demonstrated each of these concepts using the following example classes:
 * [Angle](https://raw.githubusercontent.com/wiki/craterdog/go-development-tools/example/Angle.go)
 * [Array](https://raw.githubusercontent.com/wiki/craterdog/go-development-tools/example/Array.go)
 * [Association](https://raw.githubusercontent.com/wiki/craterdog/go-development-tools/example/Association.go)
 * [Catalog](https://raw.githubusercontent.com/wiki/craterdog/go-development-tools/example/Catalog.go)

Following this class-base model along with our coding conventions makes
writing—and generating—good Go code modules easier to produce, understand and
maintain.

We end the way we began—with our five maxims:

> "Say what you mean, and mean what you say."
>
> "Avoid global variables—anyone can mess with them at any time."
>
> "Aim for a _Goldilocks_ level of abstraction."
>
> "Concrete classes should only depend on abstract declarations, not the other way around."
>
> "Don't spend time writing code that can be automatically generated."

Now, _Go_ forth and write—or better yet, generate—beautiful code...

Please direct any questions or comments to [craterdog@gmail.com](mailto:craterdog@gmail.com?subject=Craterdog-Go%20Coding%20Conventions)
