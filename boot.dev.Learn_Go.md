# General notes

Go is garbage collected. When you compile a program it includes a small amount
of extra code in the executable binary called the Go Runtime. One of the
purposes of that runtime is to clean up unused memory at runtime.

# Variable declaration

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

# Types

## Type Sizes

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

# Conditionals

# Comments

Single line comments are performed with `//` and multi-line comments are:

```go
/*
    This is my
    cool comment
*/

```
