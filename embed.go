package jarn

import "embed"

// Assets bundles the Jarn blueprint files directly into the single binary.
//
//go:embed all:.agents templates
var Assets embed.FS
