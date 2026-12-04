# Naive Bayes Spam Classifier

A lightweight email spam classifier written in Go, using the [Multinomial Naive Bayes algorithm](https://en.wikipedia.org/wiki/Naive_Bayes_classifier).

It learns from labelled spam and ham emails, builds a probability model, and uses that model to classify new emails.

![](screen.png)

## Features

- Multinomial Naive Bayes classification
- Laplace smoothing to handle unseen word probabilities
- Log probabilities to prevent numerical underflow
- Word frequency-based classification
- Model serialization using Go's "encoding/gob"
- Simple command-line interface

## Requirements

- Go 1.27 or later

## Installation

### Self Build (recommended as it comes with tests and preloaded model data)

Clone the repository:

```
git clone https://github.com/NullDonut/naive-bayees
cd naive-bayees
```

Build the application:

```
go build -o naive-bayes .
```

### Release Installation

- Install Release for your os and model.gob file from the Releases.

## Usage

### Training

Train the classifier using the provided datasets:

```
./naive-bayes -train
```

This generates a "model.gob" file containing the trained probability model.

### Classifying an email

Pass an email text file using the "-file" flag:

```
./naive-bayes -file ./emails/example.txt
```

The classifier compares the calculated spam and ham probabilities and prints the predicted category.
There are various inpendendent tests present in tests/ folder you can use it verify the model.

### Training Datasets

The project uses the Enron email datasets:

- Enron 1
- Enron 2
- Enron 5

## How It Works

The classifier:

1. Reads labelled spam and ham emails during training.
2. Builds word-frequency maps for both categories.
3. Calculates prior and conditional probabilities.
4. Applies Laplace smoothing.
5. Saves the trained model to "model.gob".
6. Uses log probabilities to classify new emails.

## References
Real World Spam Test: https://github.com/apache/spamassassin/blob/trunk/sample-spam.txt
Enron Tests: https://www2.aueb.gr/users/ion/data/enron-spam/
