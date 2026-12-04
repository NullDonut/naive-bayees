package main

import (
	"bytes"
	_ "embed"
	"encoding/gob"
	"flag"
	// "fmt"
	"log"
	"naiv-bayes/trainer"
	"os"
)

//go:embed model.gob
var modelData []byte

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	var model trainer.ModelData
	err := gob.NewDecoder(bytes.NewReader(modelData)).Decode(&model)
	if err != nil {
		log.Fatal(err)
	}
	train := flag.Bool("train", false, "train and save the model")
	flag.Parse()

	if *train {
		fp, err := os.Create("../model.gob")
		check(err)
		check(gob.NewEncoder(fp).Encode(trainer.Train()))
		check(fp.Close())
	}
}
