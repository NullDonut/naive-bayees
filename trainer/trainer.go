package trainer

import (
	"fmt"
	"io/fs"
	// "log"
	"maps"
	// "math"
	"os"
	"path/filepath"
	"strings"
)

// const TestFile string = "../enron5/spam/0002.2001-05-25.SA_and_HP.spam.txt"

type info struct {
	TotalWordsCount int
	FilesCount      int
}
type ModelData struct {
	P_spam    float64
	P_ham     float64
	Spam_prob map[string]float64
	Ham_prob  map[string]float64
}

func Train() ModelData {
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

	// Testing Part
	//
	// testbow := map[string]int{}
	// spam_score := math.Log(p_spam)
	// ham_score := math.Log(p_ham)
	// var infos info // Not needed added cause i nid as a parameter in addFileToMap
	// addFileToMap(TestFile, testbow, &infos)
	// for tok := range testbow {
	// 	if spamProb[tok] != 0 {
	// 		spam_score += math.Log(spamProb[tok])
	// 	}
	// 	if hamProb[tok] != 0 {
	// 		ham_score += math.Log(hamProb[tok])
	// 	}
	// }
	// log.Printf("Spam Score: %v \n", spam_score)
	// log.Printf("Ham Score: %v \n", ham_score)
	//
	// if ham_score > spam_score {
	// 	fmt.Println("It is Ham")
	// } else {
	// 	fmt.Println("It is spam")
	// }
	model := ModelData{
		Spam_prob: spamProb,
		Ham_prob:  hamProb,
		P_spam:    p_spam,
		P_ham:     p_ham,
	}

	return model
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
