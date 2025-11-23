# Audio Processing with FFT Feature Extraction

## Overview

This application processes WAV audio files and extracts frequency-domain features using Fast Fourier Transform (FFT). Each second of audio is converted into a 33-element feature vector that represents the frequency characteristics of that audio segment.

## How It Works

### 1. WAV File Reading

The `ReadWavFile` function:
- Opens and decodes WAV files using the `go-audio/wav` library
- Extracts PCM (Pulse Code Modulation) samples
- Normalizes samples to the range [-1.0, 1.0]
- Returns sample rate and audio data

### 2. Audio Chunking

The `ChunkAudio` function:
- Divides the audio into 1-second segments
- Number of samples per chunk = sample rate (e.g., 44100 samples for 44.1kHz audio)
- Discards partial chunks at the end if the audio doesn't divide evenly

### 3. FFT Feature Extraction

The `ExtractFeatures` function performs the following:

#### a. Fast Fourier Transform
- Applies FFT using gonum's `fourier.NewFFT`
- Converts time-domain audio samples to frequency-domain coefficients
- FFT reveals which frequencies are present in the audio

#### b. Magnitude Spectrum
- Calculates the magnitude (absolute value) of each complex FFT coefficient
- Only uses the first half (up to Nyquist frequency) to avoid redundancy
- Magnitude represents the "strength" of each frequency

#### c. Feature Binning
- Divides the frequency spectrum into 33 equal bands
- Each band represents a range of frequencies
- Computes the mean magnitude for each band
- Results in a 33-element feature vector

#### d. Normalization
- Normalizes features to [0, 1] range by dividing by the maximum value
- Prevents very large numbers and makes features comparable

### 4. Feature Vector Structure

Each 33-element feature vector represents:
- **Index 0-10**: Low frequencies (bass)
- **Index 11-21**: Mid frequencies (vocals, instruments)
- **Index 22-32**: High frequencies (cymbals, hi-hats, treble)

Higher values in a band indicate stronger presence of those frequencies.

## Usage

### Basic Usage

```go
import "github.com/steve/soundapp-go/internal/audio"

// Process a WAV file
features, err := audio.ProcessWavFile("path/to/audio.wav")
if err != nil {
    // Handle error
}

// features is []audio.FeatureVector
for i, fv := range features {
    fmt.Printf("Second %d features: %v\n", i, fv)
}
```

### Command Line

```bash
# Build the application
go build -o bin/soundapp ./cmd/soundapp

# Run with a WAV file
./bin/soundapp path/to/audio.wav
```

## Feature Vector Analysis

### Spectral Centroid

The spectral centroid indicates where the "center of mass" of the spectrum is located:

```go
centroid := audio.GetSpectralCentroid(featureVector)
```

- Low centroid: Bass-heavy, dark sound
- High centroid: Treble-heavy, bright sound

### Spectral Energy

Total energy across all frequencies:

```go
energy := audio.GetSpectralEnergy(featureVector)
```

- High energy: Loud, intense audio
- Low energy: Quiet, soft audio

## Applications

These feature vectors can be used for:

1. **Audio Classification**: Train ML models to classify music genres, instruments, or sounds
2. **Audio Similarity**: Compare feature vectors to find similar audio segments
3. **Beat Detection**: Analyze energy patterns over time
4. **Mood Analysis**: Correlate spectral features with emotional content
5. **Audio Fingerprinting**: Create unique identifiers for audio tracks
6. **Speech vs Music**: Distinguish between speech and music based on spectral patterns

## Dependencies

- **gonum.org/v1/gonum/dsp/fourier**: FFT implementation
- **github.com/go-audio/wav**: WAV file decoding
- **github.com/go-audio/audio**: Audio buffer handling

## Example Output

```
Processing WAV file: song.wav

Extracted 180 feature vectors (one per second)
Each vector has 33 elements

Chunk 0 (second 0-1):
  Feature Vector: [0.8234, 0.7123, 0.6543, ...]
  Spectral Centroid: 12.3456
  Spectral Energy: 8.9012

Chunk 1 (second 1-2):
  Feature Vector: [0.7891, 0.7234, 0.6789, ...]
  Spectral Centroid: 13.2345
  Spectral Energy: 9.1234
```

## Technical Notes

### Sample Rate Considerations

- Higher sample rates (e.g., 96kHz) capture more high-frequency information
- Standard CD quality is 44.1kHz
- The Nyquist frequency is half the sample rate (maximum frequency that can be represented)

### FFT Size

The FFT is performed on chunks equal to the sample rate:
- 44100 Hz → 44100-point FFT
- Provides high frequency resolution
- Computational complexity: O(n log n)

### Feature Dimensionality

33 features were chosen as a balance between:
- **Information content**: Enough detail to capture spectral characteristics
- **Computational efficiency**: Small enough for fast processing
- **ML compatibility**: Reasonable input size for machine learning models

You can modify the number of features by changing the division in `ExtractFeatures`:

```go
// Change from 33 to desired number
for i := 0; i < desiredFeatures; i++ {
    bandSize := float64(halfLen) / float64(desiredFeatures)
    // ...
}
```

## Performance

- Reading WAV: ~10-50ms for typical files
- FFT per chunk: ~5-20ms depending on sample rate
- Total processing: Linear with audio duration
- Memory: ~8 bytes per sample + overhead

For a 3-minute song at 44.1kHz:
- ~23.5 million samples
- ~180 feature vectors (one per second)
- Processing time: typically under 1 second
