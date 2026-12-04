package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

var totalCount = 0

func main() {
	hbow := map[string]int{} // Bowl of Soup of Words :0
	sbow := map[string]int{}

	hamDataSetFolder := "./enron1/ham/"
	spamDataSetFolder := "./enron1/spam/"

	addDirToBowl(hamDataSetFolder, hbow)
	addDirToBowl(spamDataSetFolder, sbow)

	// for tok := range bow {
	// 	// fmt.Printf("%v -> %v\n", tok, bow[tok])
	// }
	fmt.Printf("Total Count: %v \n", totalCount)

}

func addFileToMap(filePath string, bow map[string]int) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Error during reading: %v \n", err)
	}
	for tok := range strings.FieldsSeq(string(data)) {
		totalCount += 1
		bow[tok] += 1
	}
}
func addDirToBowl(dataSetFolder string, bow map[string]int) {
	err := filepath.WalkDir(dataSetFolder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			addFileToMap(path, bow)
		}
		return nil
	})

	if err != nil {
		fmt.Printf("Error: %v \n", err)
	}
}
