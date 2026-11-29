package main

import (
	"fmt"
	"os"

	"github.com/lucianoCircelli/id-ipsofacto-pro/internal/identity"
)

const usage = `Usage:
  idctl validate
  idctl build
  idctl verify`

func main() {
	if len(os.Args) != 2 {
		fail(usage)
	}

	switch os.Args[1] {
	case "validate":
		runValidate()

	case "build":
		fail("build is not implemented yet")

	case "verify":
		fail("verify is not implemented yet")

	default:
		fail(fmt.Sprintf(
			"unknown command %q\n\n%s",
			os.Args[1],
			usage,
		))
	}
}

func runValidate() {
	results, err := identity.ValidateRepository(".")
	if err != nil {
		fail("validation stopped: " + err.Error())
	}

	problemCount := 0

	for _, result := range results {
		if len(result.Messages) == 0 {
			fmt.Printf("OK    %s\n", result.File)
			continue
		}

		fmt.Printf("FAIL  %s\n", result.File)

		for _, message := range result.Messages {
			fmt.Printf("      - %s\n", message)
			problemCount++
		}
	}

	if problemCount > 0 {
		fail(fmt.Sprintf(
			"validation failed with %d problem(s)",
			problemCount,
		))
	}

	fmt.Printf(
		"\nValidation successful: %d documents checked.\n",
		len(results),
	)
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}
