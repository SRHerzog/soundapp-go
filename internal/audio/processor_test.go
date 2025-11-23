package audio

import (
	"testing"
)

func TestChunkAudio(t *testing.T) {
	// Create mock WAV data: 3 seconds at 44100 Hz
	sampleRate := 44100
	wavData := &WavData{
		SampleRate: sampleRate,
		Samples:    make([]float64, sampleRate*3),
		NumSamples: sampleRate * 3,
	}

	// Fill with test data
	for i := range wavData.Samples {
		wavData.Samples[i] = 0.5
	}

	chunks := ChunkAudio(wavData)

	// Should have 3 chunks
	if len(chunks) != 3 {
		t.Errorf("Expected 3 chunks, got %d", len(chunks))
	}

	// Each chunk should have sampleRate samples
	for i, chunk := range chunks {
		if len(chunk) != sampleRate {
			t.Errorf("Chunk %d: expected %d samples, got %d", i, sampleRate, len(chunk))
		}
	}
}

func TestExtractFeatures(t *testing.T) {
	// Create a simple test chunk (1 second at 44100 Hz)
	chunk := make([]float64, 44100)

	// Fill with a simple sine wave
	for i := range chunk {
		chunk[i] = 0.5
	}

	features := ExtractFeatures(chunk)

	// Should have 33 features
	if len(features) != 33 {
		t.Errorf("Expected 33 features, got %d", len(features))
	}

	// Features should be normalized (between 0 and 1)
	for i, f := range features {
		if f < 0 || f > 1 {
			t.Errorf("Feature %d out of range [0,1]: %f", i, f)
		}
	}
}

func TestGetSpectralCentroid(t *testing.T) {
	// Test with a simple feature vector
	var fv FeatureVector
	for i := range fv {
		fv[i] = float64(i) / 33.0
	}

	centroid := GetSpectralCentroid(fv)

	// Centroid should be in valid range
	if centroid < 0 || centroid > 33 {
		t.Errorf("Centroid out of expected range: %f", centroid)
	}
}

func TestGetSpectralEnergy(t *testing.T) {
	// Test with a simple feature vector
	var fv FeatureVector
	for i := range fv {
		fv[i] = 0.5
	}

	energy := GetSpectralEnergy(fv)

	// Energy should be positive
	if energy <= 0 {
		t.Errorf("Expected positive energy, got %f", energy)
	}

	// Test with zero vector
	var zeroFv FeatureVector
	zeroEnergy := GetSpectralEnergy(zeroFv)
	if zeroEnergy != 0 {
		t.Errorf("Expected zero energy for zero vector, got %f", zeroEnergy)
	}
}
