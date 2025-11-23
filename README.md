# soundapp-go

A Go application for audio processing that extracts frequency-domain features from WAV files using Fast Fourier Transform (FFT).

## Features

- WAV file reading and decoding
- 1-second audio chunking
- FFT-based feature extraction
- 33-element feature vectors per second of audio
- Spectral analysis (centroid, energy)

## Installation

```bash
go mod download
```

## Build

```bash
go build -o bin/soundapp ./cmd/soundapp
```

## Usage

### Command Line

```bash
# Run with a WAV file
./bin/soundapp path/to/audio.wav

# Or use go run
go run ./cmd/soundapp path/to/audio.wav
```

### As a Library

```go
import "github.com/steve/soundapp-go/internal/audio"

// Process a WAV file and get feature vectors
features, err := audio.ProcessWavFile("audio.wav")
if err != nil {
    log.Fatal(err)
}

// Each feature is a 33-element vector representing 1 second of audio
for i, fv := range features {
    fmt.Printf("Second %d: %v\n", i, fv)

    // Get spectral metrics
    centroid := audio.GetSpectralCentroid(fv)
    energy := audio.GetSpectralEnergy(fv)
}
```

## How It Works

1. **Read WAV File**: Decodes PCM audio data
2. **Chunk Audio**: Divides into 1-second segments
3. **Apply FFT**: Transforms time-domain to frequency-domain
4. **Extract Features**: Creates 33-element vectors from frequency spectrum

See [AUDIO_PROCESSING.md](AUDIO_PROCESSING.md) for detailed technical documentation.

## Test

```bash
go test ./...
```

## Dependencies

- [gonum](https://gonum.org/) - FFT implementation
- [go-audio](https://github.com/go-audio) - WAV file handling

## Use Cases

- Audio classification and machine learning
- Music genre detection
- Beat and tempo analysis
- Audio similarity comparison
- Sound event detection
