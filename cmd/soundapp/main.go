package main

import (
	"fmt"
	"os"

	"github.com/steve/soundapp-go/internal/audio"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: soundapp <path-to-wav-file>")
		fmt.Println("\nExample:")
		fmt.Println("  soundapp audio.wav")
		os.Exit(1)
	}

	wavFile := os.Args[1]

	fmt.Printf("Processing WAV file: %s\n", wavFile)

	// Process the WAV file and extract feature vectors
	features, err := audio.ProcessWavFile(wavFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error processing WAV file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nExtracted %d feature vectors (one per second)\n", len(features))
	fmt.Printf("Each vector has %d elements\n\n", len(features[0]))

	// Display the feature vectors
	for i, fv := range features {
		fmt.Printf("Chunk %d (second %d-%d):\n", i, i, i+1)
		fmt.Printf("  Feature Vector: [")
		for j, val := range fv {
			if j > 0 {
				fmt.Printf(", ")
			}
			fmt.Printf("%.4f", val)
		}
		fmt.Printf("]\n")

		// Display some derived metrics
		centroid := audio.GetSpectralCentroid(fv)
		energy := audio.GetSpectralEnergy(fv)
		fmt.Printf("  Spectral Centroid: %.4f\n", centroid)
		fmt.Printf("  Spectral Energy: %.4f\n\n", energy)
	}

	fmt.Printf("Processing complete!\n")
}
