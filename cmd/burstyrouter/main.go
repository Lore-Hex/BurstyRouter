// Command burstyrouter serves local and cloud models from one endpoint.
//
// The program itself lives in github.com/Lore-Hex/AllRouter; this command runs
// it with BurstyRouter's names for settings, headers, metrics and files.
package main

import "github.com/Lore-Hex/AllRouter/app"

// version is set at release time with -ldflags "-X main.version=...".
var version string

func main() { app.Main(app.BurstyRouter, version) }
