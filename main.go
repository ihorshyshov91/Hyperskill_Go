package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Directory is not specified")
		return
	}

	root := os.Args[1]

	// Walk through the directory tree. We only print files (not directories).
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// If an error occurs while walking, print it and continue.
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return nil
		}
		if !d.IsDir() {
			fmt.Println(path)
		}
		return nil
	})
}
