package trainer

import (
	"fmt"
	"io/fs"
	"log"
	"maps"
	// "math"
	"encoding/gob"
	"os"
	"path/filepath"
	"strings"
)

// const TestFile string = "../enron5/spam/0002.2001-05-25.SA_and_HP.spam.txt"

type Info struct {
	TotalWordsCount int
	FilesCount      int
}
type ModelData struct {
	P_spam    float64
	P_ham     float64
	Spam_prob map[string]float64
	Ham_prob  map[string]float64
}

func Train() {
	var hinfo Info
	var sinfo Info

	hbow := map[string]int{} // Bowl of Soup of Words :0
	sbow := map[string]int{}
	allbow := map[string]int{}

	allBowUniqueCount := 0

	AddDirToBowl("./enron1/ham/", hbow, &hinfo)
	AddDirToBowl("./enron2/ham/", hbow, &hinfo)
	AddDirToBowl("./enron5/ham/", hbow, &hinfo)
	AddDirToBowl("./enron1/spam/", sbow, &sinfo)
	AddDirToBowl("./enron2/spam/", sbow, &sinfo)
	AddDirToBowl("./enron5/spam/", sbow, &sinfo)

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
		spam_count := sbow[i] + 1 //Smoothing so Add 1 so no divide zero issue
		spamProb[i] = float64(spam_count) / float64(sinfo.TotalWordsCount+allBowUniqueCount)
		ham_count := hbow[i] + 1
		hamProb[i] = float64(ham_count) / float64(hinfo.TotalWordsCount+allBowUniqueCount)
	}

	// Testing Part
	//
	// testbow := map[string]int{}
	// spam_score := math.Log(p_spam)
	// ham_score := math.Log(p_ham)
	// var infos info // Not needed Added cause i nid as a parameter in AddFileToMap
	// AddFileToMap(TestFile, testbow, &infos)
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
	fp, err := os.Create("./model.gob")
	check(err)
	check(gob.NewEncoder(fp).Encode(model))
	check(fp.Close())

}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func AddFileToMap(filePath string, bow map[string]int, groupInfo *Info) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Error during reading: %v \n", err)
	}
	for tok := range strings.FieldsSeq(string(data)) {
		tok = strings.ToLower(tok)
		tok = strings.Trim(tok, ".,!?;:\"'()[]{}<>")
		if tok == "" {
			continue
		}
		groupInfo.TotalWordsCount += 1
		bow[tok] += 1
	}
}
func AddDirToBowl(dataSetFolder string, bow map[string]int, groupInfo *Info) {
	err := filepath.WalkDir(dataSetFolder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			groupInfo.FilesCount += 1
			AddFileToMap(path, bow, groupInfo)
		}
		return nil
	})

	if err != nil {
		fmt.Printf("Error: %v \n", err)
	}
}
