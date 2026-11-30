---
Title: Configuration Management
Created: 2026-11-29T15:57:33-08:00
Updated: 2026-11-29T15:57:33-08:00
Tags: decision config-management
---

# Configuration Management

This one is simple: I like loading apps via envars (there are definitely complications and limits this brings, but it works for me for now) and I want to pick one of the many many libraries that will do most of that for me.

A quick search brought me to [Seth Vargo's envconfig][c65527]. It's new and so it's not the most popular, but I know Seth personally and that made me want to give it a try.

As such, the pattern is simple and familiar:
  - A struct with all of the startup fields, envars from which they load, and flags like default values or whether or not it's a required variable
  - Run the library's "load from environment" and handle any errors
  - Pass the fields within the newly populated struct as the application gets set up

Simple!

<!-- Links -->

[c65527]: https://pkg.go.dev/github.com/sethvargo/go-envconfig
