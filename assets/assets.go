/*
Copyright © 2023 David Aparicio david.aparicio@free.fr
*/

// Package assets holds the files embedded in the binary.
package assets

import _ "embed" // for the go:embed directive

// DefaultMusic is the MP3 played when no other file is given.
//
//go:embed mp3/ubuntu_desktop_login.mp3
var DefaultMusic []byte
