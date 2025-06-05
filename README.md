
# test-modernc-libqbe 🚀

A minimal Go project demonstrating how to use the [libqbe](https://c9x.me/compile/) library from Go via [modernc.org/libqbe](https://pkg.go.dev/modernc.org/libqbe). 🦫

## Prerequisites 🛠️

- Go 1.24 or newer 🏗️
- C compiler (for building libqbe) 🧰

## Installation 📦

Clone this repository and install dependencies:

```bash
git clone github.com/corani/test-modernc-libqbe
cd test-modernc-libqbe
```

## Running ▶️

```bash
go run .
```

This will generate Assembly for the included IR snippet, compile it using the system's `cc` and run it. 🎉