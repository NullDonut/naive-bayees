package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type info struct {
	TotalWordsCount  int
	UniqueWordsCount int
	FilesCount       int
}

func main() {
	var hinfo info
	var sinfo info

	hbow := map[string]int{} // Bowl of Soup of Words :0
	sbow := map[string]int{}

	hamDataSetFolder := "./enron1/ham/"
	spamDataSetFolder := "./enron1/spam/"

	addDirToBowl(hamDataSetFolder, hbow, &hinfo)
	addDirToBowl(spamDataSetFolder, sbow, &sinfo)

	// for tok := range bow {
	// 	// fmt.Printf("%v -> %v\n", tok, bow[tok])
	// }
	fmt.Printf("Spam Count: %v \n", sinfo.TotalWordsCount)
	fmt.Printf("Ham Count: %v \n", hinfo.TotalWordsCount)

}

func addFileToMap(filePath string, bow map[string]int, groupInfo *info) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Error during reading: %v \n", err)
	}
	for tok := range strings.FieldsSeq(string(data)) {
		tok = strings.ToLower(tok)
		groupInfo.TotalWordsCount += 1
		bow[tok] += 1
	}
}
func addDirToBowl(dataSetFolder string, bow map[string]int, groupInfo *info) {
	err := filepath.WalkDir(dataSetFolder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			addFileToMap(path, bow, groupInfo)
		}
		return nil
	})

	if err != nil {
		fmt.Printf("Error: %v \n", err)
	}
}
