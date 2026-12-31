package main

import "runtime/debug"

func VersionString() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		return normalizeVersion(info.Main.Version)
	}

	return "dev"
}

func normalizeVersion(v string) string {
	if v == "(devel)" {
		return "dev"
	}
	return v
}
