---
Title: Error Hierarchy
Created: 2026-11-29T00:32:08-08:00
Updated: 2026-11-29T00:32:08-08:00
Tags: decision error-handling
---

# Error Hierarchy

## Convention over Configuration

Here's something that annoys me about working in a long-lived Go codebase that's changed many hands: while Go is fantastic about backward compatibility, a lot of the meta around how to do things, some of which has been subject of discussion since the early days of the language, has changed drastically. And without a higher authority to appeal to, many engineers of many different levels of skill have decided to the same things in many different ways.

I'm no deep lover of Ruby on Rails but I can appreciate that "Convention over Configuration" was meant to put an end to the philosophical debates on the best way to concatenate a string or sort an array.

## Error Handling

As you'd expect, one of the many many things that developers can disagree on is _error handling_. In fact, it's an infamous problem within Golang and the core development team tried to add better
support for it, but eventually just decided to [let fire burn][489cf3].

## My Approach

I really, really like typed errors. Python's [exception hierarchy][82f4c4] is something I continue to miss as I work in Go. It still makes sense to me to maintain a logical hierarchy, even if the
language has no formal support. Especially if, as I do, one considers nested errors to be a trail of breadcrumbs from the top of the application downward.

But Go doesn't have types or inheritance. What it does have is error wrapping.

This showcase project has room to grow but at the moment it's a very simple one. So, I'm thinking a simple tree of errors where the leaves wrap up to the root.

```go
package main

var (
    RootError    = errors.New("problem with application")
    PackageError = fmt.Errorf("%w: problem within package", RootError)
)

func main() {
	runtimeError := fmt.Errorf("%w: runtime error", PackageError)
	fmt.Println(errors.Is(runtimeError, PackageError))
}

// output:
//   true
//   true
```

In a small codebase this will be easy to maintain, but in larger ones it could get hairy to maintain a sensible tree. To nip that in the bud, I'll keep all of them in a `wellknown` package and I'll even format it a bit fancy for easy eye scanning.

The upside is it'll be easy to read. The downside is it'll violate the idea that we should keep
errors within the package of which they're a member. But, we'll cross that bridge when we come to it.

<!-- Links -->

[489cf3]: https://go.dev/blog/error-syntax
[82f4c4]: https://docs.python.org/3/builtins/exceptions.html#exception-hierarchy
