package cpsat

// Build settings for cgo. There are no C files here: the header and the library
// both come from the installed OR-Tools. These flags find Homebrew's on macOS.
// Set CGO_CFLAGS and CGO_LDFLAGS for any other location.

/*
#cgo darwin CFLAGS: -I/opt/homebrew/include -I/usr/local/include
#cgo darwin LDFLAGS: -L/opt/homebrew/lib -L/usr/local/lib
#cgo LDFLAGS: -lortools
*/
import "C"
