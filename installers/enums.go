package installers

type PackageType string

const (
	Apt    PackageType = "apt"
	Github PackageType = "github"
	Brew   PackageType = "brew"
)
