package installers

import (
	"fmt"
	"github.com/fatih/color"
	"os/exec"
	"strings"

	"github.com/sethen/layla/utilities"
)

func getAptPackageDetails(name string, command string, path string) {
	cmd := exec.Command("apt", "list", "-a", command)
	output, err := cmd.Output()

	if err != nil {
		panic(err)
	}

	lines := strings.Split(string(output), "\n")
	var version string

	for _, line := range lines {
		if strings.Contains(line, "[installed]") {
			fields := strings.Fields(line)
			if len(fields) > 1 {
				version = fields[1]
			}
		}
	}

	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(color.GreenString("✓ %s is already installed\n", name))
	b.WriteString(fmt.Sprintf("command: %s\n", color.GreenString(command)))
	b.WriteString(fmt.Sprintf("path: %s\n", color.YellowString(path)))

	if version == "" {
		b.WriteString(color.RedString("version: could not read, check documentation\n"))
	} else {
		b.WriteString(color.YellowString("version: %s\n", version))
	}

	fmt.Print(b.String())
}

func installAptPackage(pkg Package) error {
	command := utilities.GetCommandNameFromManifest(pkg.Name)
	path, err := exec.LookPath(command)

	if err == nil {
		getAptPackageDetails(pkg.Name, command, path)

		return nil
	}

	var packageName string

	if pkg.Version == "latest" {
		packageName = pkg.Name
	} else {
		packageName = pkg.Name + "=" + pkg.Version
	}

	cmd := exec.Command("sudo", "apt-get", "install", packageName, "-y")
	output, err := cmd.CombinedOutput()

	fmt.Println()

	if err != nil {
		color.Red("𐄂 failed to install %s: %v\nOutput: %s", pkg.Name, err, output)
	} else {
		color.Yellow("! installing %s", pkg.Name)
		fmt.Println()
		fmt.Printf("%s\n", output)
	}

	fmt.Println()

	return nil
}

func InstallPackage(pkg Package) error {
	switch pkg.Type {
	case Apt:
		return installAptPackage(pkg)
	default:
		return fmt.Errorf("unknown package type: %s", pkg.Type)
	}
}
