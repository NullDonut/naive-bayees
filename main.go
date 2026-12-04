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
	const TestFile string = "./enron1/ham/0001.1999-12-10.farmer.ham.txt"
	var model trainer.ModelData

	train := flag.Bool("train", false, "train and save the model")
	flag.Parse()

	if *train {
		trainer.Train()
		return
	}
	file, err := os.Open("./model.gob")
	if err != nil {
		log.Printf("model.gob not found in current folder so exiting...\n")
		return
	}
	defer file.Close()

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
	trainer.AddFileToMap(TestFile, testbow, &allInfo)
	for tok := range testbow {
		if spamProb[tok] != 0 {
			spam_score += math.Log(spamProb[tok])
		}
		if hamProb[tok] != 0 {
			ham_score += math.Log(hamProb[tok])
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
