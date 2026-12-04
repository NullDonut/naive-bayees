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

	for range sbow {
		sinfo.UniqueWordsCount += 1
	}
	for range hbow {
		hinfo.UniqueWordsCount += 1
	}

	fmt.Printf("Spam Count: %v -> \n", sinfo)
	fmt.Printf("Ham Count: %v -> \n", hinfo)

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
			groupInfo.FilesCount += 1
			addFileToMap(path, bow, groupInfo)
		}
		return nil
	})

	if err != nil {
		fmt.Printf("Error: %v \n", err)
	}
}
