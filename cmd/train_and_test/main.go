package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"
	"strings"

	"github.com/steve/soundapp-go/internal/classifier"
)

func main() {
	// Define the data directory
	dataDir := "data"

	// Find all WAV files
	wavFiles, err := filepath.Glob(filepath.Join(dataDir, "*.wav"))
	if err != nil {
		log.Fatalf("Failed to find WAV files: %v", err)
	}

	if len(wavFiles) == 0 {
		log.Fatalf("No WAV files found in %s directory", dataDir)
	}

	// Categorize files by instrument
	var trumpetFiles []string
	var saxophoneFiles []string

	for _, file := range wavFiles {
		filename := filepath.Base(file)
		if strings.Contains(filename, "Trumpet") {
			trumpetFiles = append(trumpetFiles, file)
		} else if strings.Contains(filename, "Alto") || strings.Contains(filename, "Tenor") {
			saxophoneFiles = append(saxophoneFiles, file)
		}
	}

	fmt.Printf("Found %d trumpet files\n", len(trumpetFiles))
	fmt.Printf("Found %d saxophone files (Alto + Tenor)\n", len(saxophoneFiles))
	fmt.Println()

	// Prepare training data for trumpet model
	trumpetTrainingData := make([]classifier.TrainingData, len(trumpetFiles))
	for i, file := range trumpetFiles {
		trumpetTrainingData[i] = classifier.TrainingData{
			WavFilePath: file,
			Category:    "trumpet",
		}
	}

	// Train trumpet model
	fmt.Println("Training trumpet model...")
	trumpetModel, err := classifier.TrainInstrumentModel(trumpetTrainingData)
	if err != nil {
		log.Fatalf("Failed to train trumpet model: %v", err)
	}
	fmt.Println("Trumpet model trained successfully!")
	fmt.Println()

	// Prepare training data for saxophone model
	saxophoneTrainingData := make([]classifier.TrainingData, len(saxophoneFiles))
	for i, file := range saxophoneFiles {
		saxophoneTrainingData[i] = classifier.TrainingData{
			WavFilePath: file,
			Category:    "saxophone",
		}
	}

	// Train saxophone model
	fmt.Println("Training saxophone model...")
	saxophoneModel, err := classifier.TrainInstrumentModel(saxophoneTrainingData)
	if err != nil {
		log.Fatalf("Failed to train saxophone model: %v", err)
	}
	fmt.Println("Saxophone model trained successfully!")
	fmt.Println()

	// Test all files against both models
	fmt.Println("Testing all files against both models...")
	fmt.Println()

	// Prepare results output
	var results strings.Builder
	results.WriteString("=" + strings.Repeat("=", 79) + "\n")
	results.WriteString("  INSTRUMENT CLASSIFICATION TEST RESULTS\n")
	results.WriteString("=" + strings.Repeat("=", 79) + "\n\n")

	results.WriteString("Training Summary:\n")
	results.WriteString(fmt.Sprintf("  - Trumpet model trained on %d files\n", len(trumpetFiles)))
	results.WriteString(fmt.Sprintf("  - Saxophone model trained on %d files\n", len(saxophoneFiles)))
	results.WriteString("\n")

	results.WriteString("Test Results:\n")
	results.WriteString(strings.Repeat("-", 80) + "\n")
	results.WriteString(fmt.Sprintf("%-40s %-20s %-20s\n", "File", "Trumpet Model", "Saxophone Model"))
	results.WriteString(strings.Repeat("-", 80) + "\n")

	// Track accuracy
	trumpetCorrect := 0
	saxophoneCorrect := 0

	for _, file := range wavFiles {
		filename := filepath.Base(file)

		// Predict with trumpet model
		trumpetPrediction, err := trumpetModel.PredictWavFile(file)
		if err != nil {
			log.Printf("Warning: Failed to predict %s with trumpet model: %v", filename, err)
			trumpetPrediction = "ERROR"
		}

		// Predict with saxophone model
		saxophonePrediction, err := saxophoneModel.PredictWavFile(file)
		if err != nil {
			log.Printf("Warning: Failed to predict %s with saxophone model: %v", filename, err)
			saxophonePrediction = "ERROR"
		}

		// Determine actual category
		var actualCategory string
		if strings.Contains(filename, "Trumpet") {
			actualCategory = "trumpet"
		} else {
			actualCategory = "saxophone"
		}

		// Check accuracy
		if actualCategory == "trumpet" && trumpetPrediction == "trumpet" {
			trumpetCorrect++
		}
		if actualCategory == "saxophone" && saxophonePrediction == "saxophone" {
			saxophoneCorrect++
		}

		// Format predictions with markers
		trumpetResult := trumpetPrediction
		if actualCategory == "trumpet" && trumpetPrediction == "trumpet" {
			trumpetResult += " ✓"
		} else if actualCategory == "trumpet" && trumpetPrediction != "trumpet" {
			trumpetResult += " ✗"
		}

		saxophoneResult := saxophonePrediction
		if actualCategory == "saxophone" && saxophonePrediction == "saxophone" {
			saxophoneResult += " ✓"
		} else if actualCategory == "saxophone" && saxophonePrediction != "saxophone" {
			saxophoneResult += " ✗"
		}

		results.WriteString(fmt.Sprintf("%-40s %-20s %-20s\n", filename, trumpetResult, saxophoneResult))
	}

	results.WriteString(strings.Repeat("-", 80) + "\n\n")

	// Calculate and display accuracy
	results.WriteString("Accuracy Summary:\n")
	if len(trumpetFiles) > 0 {
		trumpetAccuracy := float64(trumpetCorrect) / float64(len(trumpetFiles)) * 100
		results.WriteString(fmt.Sprintf("  - Trumpet model on trumpet files: %.1f%% (%d/%d correct)\n",
			trumpetAccuracy, trumpetCorrect, len(trumpetFiles)))
	}
	if len(saxophoneFiles) > 0 {
		saxophoneAccuracy := float64(saxophoneCorrect) / float64(len(saxophoneFiles)) * 100
		results.WriteString(fmt.Sprintf("  - Saxophone model on saxophone files: %.1f%% (%d/%d correct)\n",
			saxophoneAccuracy, saxophoneCorrect, len(saxophoneFiles)))
	}

	results.WriteString("\n")
	results.WriteString("Legend:\n")
	results.WriteString("  ✓ = Correct prediction\n")
	results.WriteString("  ✗ = Incorrect prediction\n")
	results.WriteString("\n")
	results.WriteString("=" + strings.Repeat("=", 79) + "\n")

	// Print to console
	fmt.Println(results.String())

	// Save to file
	outputFile := "test_results.txt"
	err = ioutil.WriteFile(outputFile, []byte(results.String()), 0644)
	if err != nil {
		log.Fatalf("Failed to write results file: %v", err)
	}

	fmt.Printf("Results saved to %s\n", outputFile)
}
