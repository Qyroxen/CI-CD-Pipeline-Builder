package main

import (
	"fmt"
	"os"
)

// ci_cd_pipeline_builder - Visual CI/CD pipeline builder
func ci_cd_pipeline_builder(path string) {
	fmt.Println("========================================")
	fmt.Println("  CI-CD-Pipeline-Builder")
	fmt.Println("  Visual CI/CD pipeline builder")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("Target:", path)
	fmt.Println("Processing...")
	fmt.Println("Done!")
}

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	ci_cd_pipeline_builder(path)
}
