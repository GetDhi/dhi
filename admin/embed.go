package adminui

import "embed"

// DistFS serves the current embedded admin build output.
//
// The checked-in placeholder keeps the Go app runnable before the real
// frontend build pipeline is installed and producing assets.
//
//go:embed dist/*
var DistFS embed.FS
