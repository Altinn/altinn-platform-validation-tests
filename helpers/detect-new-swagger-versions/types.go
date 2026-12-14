package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// runTypes is the types subcommand: it writes the JSDoc typedefs of an
// OpenAPI 3.0 or 3.1 document, for a K6 client to import. It gives the exit
// code.
func runTypes(args []string) int {
	flags := flag.NewFlagSet("types", flag.ContinueOnError)
	output := flags.String("o", "", "write the typedefs to this file instead of to standard output")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "usage: go run . types [-o file.types.js] .swagger/document.json")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 1
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 1
	}
	path := flags.Arg(0)

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	doc, err := ParseDocument(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
		return 1
	}
	header := fmt.Sprintf("Generated from %s, %s %s,\nby `go run . types` in helpers/detect-new-swagger-versions. Do not edit by hand.",
		filepath.ToSlash(path), doc.Info.Title, doc.Info.Version)
	js, warnings, err := JSDoc(doc, header)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
		return 1
	}
	for _, warning := range warnings {
		fmt.Fprintf(os.Stderr, "%s: warning: %s\n", path, warning)
	}

	if *output == "" {
		_, err = os.Stdout.Write(js)
	} else {
		err = os.WriteFile(*output, js, 0644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
