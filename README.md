# Streaming Globber for Go

This repository contains a package that provides functionality very similar to
filepath.Glob, but avoids the following pitfalls (at the expense of complexity):

 - filepath.Glob cannot be cancelled. If it starts running on an extremely large
   directory tree, your goroutine is blocked until it finishes.

 - filepath.Glob collects each directory's entire contents in a slice and sorts
   it - this is expensive for large directories.

*This is not an officially supported Google product*.

Aside from avoiding those pitfalls (and, by necessity, dropping the un-spoken
promise that filepath.Glob returns directory contents sorted), this library
strives to produce the same results as filepath.Glob. In fact, if when reading
the code you think "this is an awkward retrofit of asynchronous API on to a
synchronous algorithm", your observation is correct. This code was copy-pasted
from the Go standard library and modified to provide asynchronous operation
without altering the fundamental globbing algorithm: confidence in the
algorithm's equivalence to filepath.Glob is valued before the code's independent
beauty.

## macOS (Darwin) Optimizations & Building

On macOS (Darwin), reading directory entries one-by-one via Go's standard library incurs significant context-switching overhead. This package provides an optimized directory reader for Darwin using `getattrlistbulk` via CGO to read directory entries in batches in C. This allows libc to buffer entries and reduces Go-to-C context transitions to a single transition per batch.

To build and test with Darwin optimizations enabled, ensure CGO is enabled:

```sh
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go test ./...
```

On non-Darwin platforms (or on Darwin when CGO is disabled), the library reads directory entries in chunks of 100 via standard Go `Readdirnames`.
