package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

func dirTree(out io.Writer, path string, printFiles bool) error {
	return dirTreeRec(out, path, printFiles, "")
}
func dirTreeRec(out io.Writer, path string, printFile bool, prefix string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	entries, err := file.Readdir(-1)
	if err != nil {
		return fmt.Errorf("It's not a dir")
	}

	sort.Slice(entries, func(i int, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	var filteredEntries []os.FileInfo
	for _, entry := range entries {
		if entry.IsDir() || printFile {
			filteredEntries = append(filteredEntries, entry)
		}
	}
	for i, entry := range filteredEntries {
		isLast := i == len(filteredEntries)-1

		var line strings.Builder
		line.WriteString(prefix)
		if isLast {
			line.WriteString("└───")
		} else {
			line.WriteString("├───")
		}
		line.WriteString(entry.Name())

		if !entry.IsDir() {
			if entry.Size() == 0 {
				line.WriteString(" (empty)")
			} else {
				line.WriteString(fmt.Sprintf(" (%db)", entry.Size()))
			}

		}

		fmt.Fprintln(out, line.String())

		if entry.IsDir() {
			var newprefix string
			if isLast {
				newprefix = prefix + "\t"
			} else {
				newprefix = prefix + "│\t"
			}
			subPath := path + string(os.PathSeparator) + entry.Name()
			err := dirTreeRec(out, subPath, printFile, newprefix)
			if err != nil {
				return err
			}
		}

	}
	return nil
}
func main() {
	out := os.Stdout
	if !(len(os.Args) == 2 || len(os.Args) == 3) {
		panic("usage go run main.go . [-f]")
	}
	path := os.Args[1]
	printFiles := len(os.Args) == 3 && os.Args[2] == "-f"
	err := dirTree(out, path, printFiles)
	if err != nil {
		panic(err.Error())
	}
}
