package main

import (
	"fmt"
	"log"

	"github.com/steve/soundapp-go/internal/classifier"
)

func main() {
	// Example: Training an instrument classifier
	// Each WAV file will be split into 1-second chunks, and all chunks
	// will be labeled with the same category

	trainingData := []classifier.TrainingData{
		// Piano samples
		{WavFilePath: "data/piano_sample1.wav", Category: "piano"},
		{WavFilePath: "data/piano_sample2.wav", Category: "piano"},
		{WavFilePath: "data/piano_sample3.wav", Category: "piano"},

		// Guitar samples
		{WavFilePath: "data/guitar_sample1.wav", Category: "guitar"},
		{WavFilePath: "data/guitar_sample2.wav", Category: "guitar"},
		{WavFilePath: "data/guitar_sample3.wav", Category: "guitar"},

		// Violin samples
		{WavFilePath: "data/violin_sample1.wav", Category: "violin"},
		{WavFilePath: "data/violin_sample2.wav", Category: "violin"},
		{WavFilePath: "data/violin_sample3.wav", Category: "violin"},

		// Drums samples
		{WavFilePath: "data/drums_sample1.wav", Category: "drums"},
		{WavFilePath: "data/drums_sample2.wav", Category: "drums"},
		{WavFilePath: "data/drums_sample3.wav", Category: "drums"},
	}

	// Train the model
	fmt.Println("Training instrument classifier...")
	model, err := classifier.TrainInstrumentModel(trainingData)
	if err != nil {
		log.Fatalf("Failed to train model: %v", err)
	}
	fmt.Println("Model trained successfully!")

	// Example: Predict on a new audio file
	testFile := "data/unknown_instrument.wav"
	prediction, err := model.PredictWavFile(testFile)
	if err != nil {
		log.Fatalf("Failed to predict: %v", err)
	}

	fmt.Printf("Predicted instrument for %s: %s\n", testFile, prediction)
}
