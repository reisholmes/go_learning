# General notes

Go is garbage collected. When you compile a program it includes a small amount
of extra code in the executable binary called the Go Runtime. One of the
purposes of that runtime is to clean up unused memory at runtime.

## Variable declaration

Basic Variables:

```text
bool: a boolean value, either true or false
string: a sequence of characters
int: a signed integer
float64: a floating-point number
byte: exactly what it sounds like: 8 bits of data
```

Here's a shit, but perfectly valid, way to declare a variable:

```go
var myCoolVar int
myCoolVar = 42
```

When you declare an int it automatically sets it to 0.

Declare your variables like a pro instead and save one line of code:

```go
myCoolVar := 42
```

This is called the walrus operator. Use it whenever possible but it can't be
used outside of a function, in the global/package scope.
The compiler will figure out the value being assigned to it. Positives is that
it should be obvious from the declaration what type it is.

You can also declare multiple variables on the same line:

```go
mileage, company := 80276, "Toyota"
```

Here's an example function:

```go
package main

import "fmt"

func main() {

 messageStart := "Happy Birthday! You are now"
 age:= 21
 messageEnd := "years old!"
 fmt.Println(messageStart, age, messageEnd)
}
```

`package main` lets the Go compiler know that we want this code to compile and
run as a standalone program, as opposed to being a library that's imported by
other programs.

`func main()` defines the `main`function, the entry point for a Go program.

You can't perform math operations against mismatched types, e.g.:

```go
package main

import "fmt"
func main() {
    myInt := 17
    myFloat64 := 0.5
}

total := myInt * myFloat64

```

This would throw an error. Instead you would convert the int to a float64 by
changing the total line

```go
total := float64(myInt) * myFloat64
```

## Types

Integers, uints, floats, and complex numbers all have type sizes.

Signed integers (no decimal):
`int int8 int16 int32 int64`

Unsigned integers (non-negative numbers/no decimal):
`unit unit8 unit16 unit32 unit64 unitptr`

Signed decimal numbers:
`float32 float64`

Complex numbers (a complex number has a real and imaginary part):
`complex 64 complex128`

```go
// Assign a type
// const/var NAME type = value

var myIntVar int = 2
const myIntConst int = 3
```

If you don't have a specific performance need, of using less memory, then you
can just use the "default" types:

```text
bool
string
int
uint
byte
rune
float64
complex128
```

The reason being is that if you define a specific type, and your function
expects something else (let's say you define a `uint16` and your function
expects an `int`) you'll need to convert it to the expected type.

[Further reading on default types.](https://blog.boot.dev/golang/default-native-types-golang/)

Some types can be easily converted to others, such as a float to an int:

```go
temperatureFloat := 88.26
temperatureInt := int64(temperatureFloat)
```

Note that it doesn't "round up/down", it simply cuts off the decimal point. So
in the example above it's 88. If the float was 88.86 and you converted it, it
would still be 88.

## Constants

Constants are declared with the `const` keyword.
They can't use the := short declaration syntax.

```go
const pi = 3.14159
```

Constants _can_ be primitive types like strings, integers, booleans and floats.
They _cannot_ be more complex types like slices, maps and structs.

Constants _must_ be known at compile time and _cannot_ be computed at run time.
Typically constants are static values but the following is perfectly valid:

```go
const firstName = "Lane"
const lastName = "Wagner"
const fullName = firstName + " " + lastName
```

## Formatting strings

`fmt.Printf()` - Prints a formatted string to standard out
`fmt.Sprintf()` - Returns the formatted string

`%v` variant prints any value in a default format. It's used as a catchall.

```go
s := fmt.Sprintf("I am %v years old", 10)
// I am 10 years old

s := fmt.Sprintf("I am %v years old", "way too many")
// I am way too many years old
```

You can be more specific with formatting verbs:

```go
// Boolean
s := fmt.Sprintf("I am real: %t", false)

// String
s := fmt.Sprintf("I am %s years old", "way too many")

// Integer
s := fmt.Sprintf("I am %d years old", 10)

// Float
s := fmt.Sprintf("I am %f years old", 10.253)
// I am 10.523000 years old

s := fmt.Sprintf("I am %.2f years old", 10.253)
// I am 10.52 years old
```

You can print a _type_ in a string using `%T`

```go
func main() {
 penniesPerText := float64(2)

 // don't edit below this line
 fmt.Printf("The type of penniesPerText is %T\n", penniesPerText)
}

// The type of penniesPerText is float64
```

## Runes

In Go, strings are just sequences of bytes: they can hold arbitrary data.
However, Go also has a special type, `rune`, which is an alias for `int32`. This
means that a rune is a 32-bit integer, which is large enough to hold any
Unicode code point.

When you're working with strings, you need to be aware of the encoding
(bytes -> representation). Go uses `UTF-8` encoding, which is a variable-length
encoding.

What Does This Mean?
There are 2 main takeaways:

When you need to work with individual characters in a string, you should use
the rune type. It breaks strings up into their individual characters, which
can be more than one byte long.
We can include a wide variety of Unicode characters in our strings, such as
emojis and Chinese characters, and Go will handle them just fine.

```go
func main() {
 const name = "🐻"
 fmt.Printf("constant 'name' byte length: %d\n", len(name))
 fmt.Printf("constant 'name' rune length: %d\n", utf8.RuneCountInString(name))
 fmt.Println("=====================================")
 fmt.Printf("Hi %s, so good to have you back in the arcanum\n", name)
}

/*
constant 'name' byte length: 4
constant 'name' rune length: 1
=====================================
Hi 🐻, so good to have you back in the arcanum
*/
```

## Conditionals

No parentheses around the condition
You **MUST** put the opening brace on the same line as the condition

```go
if height > 6 {
    fmt.Println("You are super tall!")
} else if height > 4 {
    fmt.Println("You are tall enough!")
} else {
    fmt.Println("You are not tall enough!")
}
```

An if conditional can have an "initial" statement. The variable(s) created in the initial statement are only defined within the scope of the if body.

```go
if INITIAL_STATEMENT; CONDITION {
}
```

Why Would I Use This?
It has two valuable purposes:

1. It's a bit shorter
2. It limits the scope of the initialized variable(s) to the if block
For example, instead of writing:

```go
length := getLength(email)
if length < 1 {
    fmt.Println("Email is invalid")
}
```

We can do:

```go
if length := getLength(email); length < 1 {
    fmt.Println("Email is invalid")
}
```

## Switch

The break statement is not required at the end of a case to stop it from falling through to the next case. The break statement is implicit in Go.

If you do want a case to fall through to the next case, you can use the fallthrough keyword.

```go
func getCreator(os string) string {
    var creator string
    switch os {
    case "linux":
        creator = "Linus Torvalds"
    case "windows":
        creator = "Bill Gates"

    // all three of these cases will set creator to "A Steve"
    case "macOS":
        fallthrough
    case "Mac OS X":
        fallthrough
    case "mac":
        creator = "A Steve"

    default:
        creator = "Unknown"
    }
    return creator
}
```

The default case does what you'd expect: it's the case that runs if none of the other cases match.

## Functions

Functions in Go can take zero or more arguments.

To make code easier to read, the variable type comes after the variable name.

For example, the following function:

```go
func sub(x int, y int) int {
    return x-y
}
```

Accepts two integer parameters and returns another integer.

Here, `func sub(x int, y int) int` is known as the "function signature".

When you have multiple values of the same type, and are next to each other in
the function signature, you only need to declare the type on the last argument

```go
func addToDatabase(hp, damage int, name string) {
  // ?
}
```

"Pass by value" means that when a variable is passed into a function, that function receives a copy of the variable. The function is unable to mutate the caller's original data.

```go
func main() {
    x := 5
    increment(x)

    fmt.Println(x)
    // still prints 5,
    // because the increment function
    // received a copy of x
}

func increment(x int) {
    x++
}
```

A function can return a value that the caller doesn't care about. We can explicitly ignore variables by using an underscore, or more precisely, the blank identifier _.

For example:

```go
func getPoint() (x int, y int) {
    return 3, 4
}

// ignore y value
x, _ := getPoint()
```

Even though getPoint() returns two values, we can capture the first one and ignore the second. In Go, the blank identifier isn't just a convention; it's a real language feature that completely discards the value.

> A return statement without arguments returns the named return values. This is
> known as a "naked" return. Naked return statements should be used only in
> short functions. They can harm readability in longer functions.

```go
func getCoords() (x, y int) {
 // x and y are initialized with zero values

 return // automatically returns x and y
}
```

Is the same as:

```go
func getCoords() (int, int) {
 var x int
 var y int
 return x, y
}
```

Go supports the ability to return early from a function. This is a powerful feature that can clean up code, especially when used as guard clauses.

Guard Clauses leverage the ability to return early from a function (or continue through a loop) to make nested conditionals one-dimensional. Instead of using if/else chains, we just return early from the function at the end of each conditional block.

```go
func divide(dividend, divisor int) (int, error) {
 if divisor == 0 {
  return 0, errors.New("can't divide by zero")
 }
 return dividend/divisor, nil
}
```

Go supports first-class and higher-order functions, which are just fancy ways of
saying "functions as values".

```go
func aggregate(a, b, c int, arithmetic func(int, int) int) int {
  firstResult := arithmetic(a, b)
  secondResult := arithmetic(firstResult, c)
  return secondResult
}
```

Anonymous functions are true to form in that they have no name.
They're useful when defining a function that will only be used once or
to create a quick closure.

Let's say we have a function conversions that accepts another function,
converter as input:

```go
func conversions(converter func(int) int, x, y, z int) (int, int, int) {
 convertedX := converter(x)
 convertedY := converter(y)
 convertedZ := converter(z)
 return convertedX, convertedY, convertedZ
}

//We could define a function normally and then pass it in by name... but it's
//usually easier to just define it anonymously:

func double(a int) int {
    return a + a
}

func main() {
    // using a named function
 newX, newY, newZ := conversions(double, 1, 2, 3)
 // newX is 2, newY is 4, newZ is 6

    // using an anonymous function
 newX, newY, newZ = conversions(func(a int) int {
     return a + a
 }, 1, 2, 3)
 // newX is 2, newY is 4, newZ is 6
}
```

### Defer

The defer keyword is a fairly unique feature of Go. It allows a function to be
executed automatically just before its enclosing function returns. The deferred
call's arguments are evaluated immediately, but the function call is not
executed until the surrounding function returns.

Deferred functions are typically used to clean up resources that are no longer
being used. Often to close database connections, file handlers and the like.

#### Multiple Defers

The location of a defer statement inside a function matters. The deferred call
is registered at the point where defer is executed, and it will run when the
function returns. If you have multiple defer statements in a single function,
they are executed in last-in, first-out order (the last deferred call runs
first).

For example, you'd want to close a file before trying to remove it:

```go
func CreateTempFile() {
 f, _ := os.Create("temp-42.txt")
 defer os.Remove(f.Name()) // executed second
 defer f.Close()           // executed first

 fmt.Fprintln(f, "How many roads must a man walk down?")
}
```

### Block Scope

Go is [_block-scoped_](https://go.dev/ref/spec#Declarations_and_scope).
Variables declared inside a block `{}` are only accessible within that block
(and its nested block).

It's a bit unusual, but occasionally you'll see a plain old explicit block. It
exists for no other reason than to create a new scope.

```go
package main

import "fmt"

func main() {
    {
        age := 19
        // this is okay
        fmt.Println(age)
    }

    // this is not okay
    // the age variable is out of scope
    fmt.Println(age)
}
```

### Closures

A [closure](https://en.wikipedia.org/wiki/Closure_(computer_programming)) is a
function that references variables from outside its own function
body. The function may access and assign to the referenced variables.

Example:

```go
package main

// function 
func adder() func(int) int {
 var sum int 
 return func(value int) int {
  sum += value
  return sum
 }
}

func main() {
 intAggregator := adder()
 intAggregator(1)
 intAggregator(4)
 intAggregator(2)

 fmt.Println(intAggregator(8))
    // 15
}
```

### Currying

Function [currying](https://en.wikipedia.org/wiki/Currying)
is a concept from functional programming and involves partial
application of functions. It allows a function with multiple arguments to be
transformed into a sequence of functions, each taking a single argument.

## Structs

Structs are used to represent structured data. Often used to group different
types of variables together.

```go
type car struct {
 brand      string
 model      string
 doors      int
 mileage    int
}
```

Structs can be nested to represent more complex entities:

```go
type car struct {
  brand string
  model string
  doors int
  mileage int
  frontWheel wheel
  backWheel wheel
}

type wheel struct {
  radius int
  material string
}

// Access using the dot . operator
myCar := car{}
myCar.frontWheel.radius = 5
```

An anonymous struct is just like a normal struct, but it is defined without a name and therefore cannot be referenced elsewhere in the code.

You can even nest anonymous structs as fields within other structs

If a struct is only meant to be used once, then it makes sense to declare it in such a way that developers down the road won't be tempted to accidentally use it again.

```go
myCar := struct {
  brand string
  model string
} {
  brand: "Toyota",
  model: "Camry",
}
```

You can embed structs to elevate and share fields between struct definitions.
Usually, the embedded struct goes at the top of the new struct for readability, but it works anywhere.

```go
type car struct {
  brand string
  model string
}

type truck struct {
  // "car" is embedded, so the definition of a
  // "truck" now also additionally contains all
  // of the fields of the car struct
  car
  bedSize int
}
```

Embedded vs. Nested
Unlike nested structs, an embedded struct's fields are accessed at the top level like normal fields.
Like nested structs, you assign the promoted fields with the embedded struct in a composite literal.

```go
lanesTruck := truck{
  bedSize: 10,
  car: car{
    brand: "Toyota",
    model: "Tundra",
  },
}

fmt.Println(lanesTruck.brand) // Toyota
fmt.Println(lanesTruck.model) // Tundra
```

In the example above, car is an embedded struct within truck. You can see that
both brand and model are accessible from the top-level, while the nested
equivalent to this object would require you to access these fields via a nested
car struct: lanesTruck.car.brand or lanesTruck.car.model.

### Struct Methods

While Go is not object-oriented, it does support methods that can be defined on
structs. Methods are just functions that have a receiver. A receiver is a
special parameter that syntactically goes before the name of the function.

```go
type rect struct {
  width int
  height int
}

// area has a receiver of (r rect)
// rect is the struct
// r is the placeholder
func (r rect) area() int {
  return r.width * r.height
}

var r = rect{
  width: 5,
  height: 10,
}

fmt.Println(r.area())
// prints 50
```

A receiver is just a special kind of function parameter. In the example above,
the r in (r rect) could just as easily have been rec or even x, y or z. By
convention, Go code will often use the first letter of the struct's name.

## Comments

Single line comments are performed with `//` and multi-line comments are:

```go
/*
    This is my
    cool comment
*/

```
