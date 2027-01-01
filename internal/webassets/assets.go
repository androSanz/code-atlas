// Package webassets contains the offline explorer. No build tools are required.
package webassets

import "embed"

//go:embed files/*
var Files embed.FS
