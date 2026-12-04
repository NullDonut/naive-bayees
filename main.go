package main

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
)

type info struct {
	TotalWordsCount int
	FilesCount      int
}

func main() {
	var hinfo info
	var sinfo info

	hbow := map[string]int{} // Bowl of Soup of Words :0
	sbow := map[string]int{}
	allbow := map[string]int{}

	allBowUniqueCount := 0

	hamDataSetFolder := "./enron1/ham/"
	spamDataSetFolder := "./enron1/spam/"

	addDirToBowl(hamDataSetFolder, hbow, &hinfo)
	addDirToBowl(spamDataSetFolder, sbow, &sinfo)

	maps.Copy(allbow, hbow)
	maps.Copy(allbow, sbow)

	for range allbow {
		allBowUniqueCount += 1
	}

	fmt.Printf("Spam Count: %v \n", sinfo)
	fmt.Printf("Ham Count: %v  \n", hinfo)

	p_spam := float64(sinfo.FilesCount) / float64(sinfo.FilesCount+hinfo.FilesCount)
	p_ham := float64(hinfo.FilesCount) / float64(sinfo.FilesCount+hinfo.FilesCount)

	fmt.Printf("P_Spam: %v \n", p_spam)
	fmt.Printf("P_Count: %v  \n", p_ham)

	spamProb := map[string]float64{}
	hamProb := map[string]float64{}

	for i := range allbow {
		spam_count := sbow[i] + 1 //Smoothing so add 1 so no divide zero issue
		spamProb[i] = float64(spam_count) / float64(sinfo.TotalWordsCount+allBowUniqueCount)
		ham_count := hbow[i] + 1
		hamProb[i] = float64(ham_count) / float64(hinfo.TotalWordsCount+allBowUniqueCount)
	}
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
