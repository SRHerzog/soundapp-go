package audio

import (
	"fmt"
	"math"
	"math/cmplx"
	"os"

	"github.com/go-audio/wav"
	"gonum.org/v1/gonum/dsp/fourier"
)

// FeatureVector represents a 33-element feature vector extracted from audio
type FeatureVector [33]float64

// WavData holds the decoded WAV file information
type WavData struct {
	SampleRate int
	Samples    []float64
	NumSamples int
}

// ReadWavFile reads a WAV file and returns the audio data
func ReadWavFile(filepath string) (*WavData, error) {
	// Open the WAV file
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open WAV file: %w", err)
	}
	defer file.Close()

	// Create WAV decoder
	decoder := wav.NewDecoder(file)
	if !decoder.IsValidFile() {
		return nil, fmt.Errorf("invalid WAV file")
	}

	// Read the entire audio buffer
	buf, err := decoder.FullPCMBuffer()
	if err != nil {
		return nil, fmt.Errorf("failed to read PCM buffer: %w", err)
	}

	// Convert int samples to float64 normalized to [-1.0, 1.0]
	samples := make([]float64, len(buf.Data))
	maxVal := float64(int32(1) << (decoder.BitDepth - 1))

	for i, sample := range buf.Data {
		samples[i] = float64(sample) / maxVal
	}

	return &WavData{
		SampleRate: int(decoder.SampleRate),
		Samples:    samples,
		NumSamples: len(samples),
	}, nil
}

// ChunkAudio divides audio samples into 1-second chunks
func ChunkAudio(wavData *WavData) [][]float64 {
	samplesPerChunk := wavData.SampleRate
	numChunks := wavData.NumSamples / samplesPerChunk

	chunks := make([][]float64, 0, numChunks)

	for i := 0; i < numChunks; i++ {
		start := i * samplesPerChunk
		end := start + samplesPerChunk

		chunk := make([]float64, samplesPerChunk)
		copy(chunk, wavData.Samples[start:end])
		chunks = append(chunks, chunk)
	}

	return chunks
}

// ExtractFeatures applies FFT to a chunk and extracts a 33-element feature vector
func ExtractFeatures(chunk []float64) FeatureVector {
	var features FeatureVector

	// Create FFT transformer
	fft := fourier.NewFFT(len(chunk))

	// Apply FFT (gonum FFT accepts float64 slice)
	coefficients := fft.Coefficients(nil, chunk)

	// We only need the first half of FFT output (Nyquist frequency)
	halfLen := len(coefficients) / 2

	// Calculate magnitude spectrum
	magnitudes := make([]float64, halfLen)
	for i := 0; i < halfLen; i++ {
		magnitudes[i] = cmplx.Abs(coefficients[i])
	}

	// Extract 33 features from the magnitude spectrum
	// Strategy: divide spectrum into 33 bands and compute mean magnitude per band
	bandSize := float64(halfLen) / 33.0

	for i := 0; i < 33; i++ {
		startIdx := int(float64(i) * bandSize)
		endIdx := int(float64(i+1) * bandSize)
		if endIdx > halfLen {
			endIdx = halfLen
		}

		// Compute mean magnitude for this band
		sum := 0.0
		count := 0
		for j := startIdx; j < endIdx; j++ {
			sum += magnitudes[j]
			count++
		}

		if count > 0 {
			features[i] = sum / float64(count)
		}
	}

	// Normalize features to prevent very large values
	maxFeature := 0.0
	for _, f := range features {
		if f > maxFeature {
			maxFeature = f
		}
	}

	if maxFeature > 0 {
		for i := range features {
			features[i] = features[i] / maxFeature
		}
	}

	return features
}

// ProcessWavFile is the main function that processes a WAV file and returns feature vectors
func ProcessWavFile(filepath string) ([]FeatureVector, error) {
	// Read the WAV file
	wavData, err := ReadWavFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("error reading WAV file: %w", err)
	}

	// Divide into 1-second chunks
	chunks := ChunkAudio(wavData)

	if len(chunks) == 0 {
		return nil, fmt.Errorf("audio file is too short (less than 1 second)")
	}

	// Extract features from each chunk
	features := make([]FeatureVector, len(chunks))
	for i, chunk := range chunks {
		features[i] = ExtractFeatures(chunk)
	}

	return features, nil
}

// GetSpectralCentroid calculates the spectral centroid from a feature vector
func GetSpectralCentroid(fv FeatureVector) float64 {
	weightedSum := 0.0
	sum := 0.0

	for i, val := range fv {
		weightedSum += float64(i) * val
		sum += val
	}

	if sum == 0 {
		return 0
	}

	return weightedSum / sum
}

// GetSpectralEnergy calculates the total spectral energy from a feature vector
func GetSpectralEnergy(fv FeatureVector) float64 {
	energy := 0.0
	for _, val := range fv {
		energy += math.Pow(val, 2)
	}
	return energy
}
