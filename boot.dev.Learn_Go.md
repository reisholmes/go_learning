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

# Type Sizes

Integers, uints, floats, and complex numbers all have type sizes.

Signed integers (no decimal):
`int int8 int16 int32 int64`

Unsigned integers (non-negative numbers/no decimal):
`unit unit8 unit16 unit32 unit64 unitptr`

Signed decimal numbers:
`float32 float64`

Complex numbers (a complex number has a real and imaginary part):
`complex 64 complex128`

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

# Comments

Single line comments are performed with `\\` and multi-line comments are:

```go
/*
    This is my
    cool comment
*/

```
