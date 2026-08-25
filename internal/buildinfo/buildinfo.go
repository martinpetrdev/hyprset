package buildinfo

// Set at build time by build script
var version string

func GetVersion() string {
	if version == "" {
		return "@devel"
	}

	return version
}
