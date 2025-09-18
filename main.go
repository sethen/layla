package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/fatih/color"
	"github.com/sethen/layla/installers"
)

func main() {
	fmt.Println()
	color.Blue("Welcome to Layla, your personal dotfile assistant!")
	fmt.Println()

	laylaConfigBytes, err := os.ReadFile("layla.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read file: %s\n", err)
		os.Exit(1)
	}

	var laylaConfig installers.LaylaJSON
	if err := json.Unmarshal(laylaConfigBytes, &laylaConfig); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to unmarshal: %s\n", err)
		os.Exit(1)
	}

	color.Yellow("! Installing packages via apt")

	var waitgroup sync.WaitGroup
	sem := make(chan struct{}, 4)

	for _, pkg := range laylaConfig.Packages {
		waitgroup.Add(1)
		go func(p installers.Package) {
			defer waitgroup.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			if err := installers.InstallPackage(p); err != nil {
				log.Printf("Error installing %s: %v", p.Name, err)
			}
		}(pkg)
	}

	waitgroup.Wait()

	fmt.Println()
	color.Blue("Thank you for using Layla, your personal dotfile assistant!")
	fmt.Println()
}
