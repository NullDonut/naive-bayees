package main

import (
	"encoding/gob"
	"flag"
	"fmt"
	"log"
	"math"
	"naiv-bayes/trainer"
	"os"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	var model trainer.ModelData

	train := flag.Bool("train", false, "train and save the model")
	inputFile := flag.String("file", "", "email file to classify")

	flag.Parse()

	if *train {
		trainer.Train()
		return
	}

	if *inputFile == "" {
		flag.Usage()
		os.Exit(1)
	}
	file, err := os.Open("./model.gob")
	if err != nil {
		log.Printf("model.gob not found in current folder so exiting...\n")
		return
	}
	defer file.Close()
	filei, erri := os.Open(*inputFile)
	if erri != nil {
		log.Printf("%s not found in current folder so exiting...\n", *inputFile)
		return
	}
	defer filei.Close()

	decoder := gob.NewDecoder(file)
	if err := decoder.Decode(&model); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Decoded :%v\n", model.P_ham)
	testbow := map[string]int{}
	p_spam := model.P_spam
	p_ham := model.P_ham
	spamProb := model.Spam_prob
	hamProb := model.Ham_prob

	spam_score := math.Log(p_spam)
	ham_score := math.Log(p_ham)
	var allInfo trainer.Info
	trainer.AddFileToMap(*inputFile, testbow, &allInfo)
	for tok, count := range testbow {
		if p, ok := spamProb[tok]; ok {
			spam_score += float64(count) * math.Log(p)
		}
		if p, ok := hamProb[tok]; ok {
			ham_score += float64(count) * math.Log(p)
		}
	}
	log.Printf("Spam Score: %v \n", spam_score)
	log.Printf("Ham Score: %v \n", ham_score)

	if ham_score > spam_score {
		fmt.Println("It is Ham")
	} else {
		fmt.Println("It is spam")
	}

}
