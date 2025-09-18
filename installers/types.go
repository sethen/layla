package installers

type LaylaJSON struct {
	Name     string            `json:"name"`
	Paths    map[string]string `json:"paths"`
	Packages []Package         `json:"packages"`
}

type Package struct {
	Type        PackageType `json:"type"`
	Name        string      `json:"name,omitempty"`
	Version     string      `json:"version,omitempty"`
	Repo        string      `json:"repo,omitempty"`
	InstallPath string      `json:"installPath,omitempty"`
}
