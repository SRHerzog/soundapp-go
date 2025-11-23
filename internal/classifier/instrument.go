package classifier

import (
	"fmt"

	"github.com/sjwhitworth/golearn/base"
	"github.com/sjwhitworth/golearn/knn"
	"github.com/steve/soundapp-go/internal/audio"
)

// InstrumentModel wraps a trained k-NN classifier for instrument classification
type InstrumentModel struct {
	classifier *knn.KNNClassifier
	classes    map[string]int
}

// TrainingData represents a single training example
type TrainingData struct {
	WavFilePath string
	Category    string
}

// TrainInstrumentModel trains a k-NN classifier on instrument audio data
// Each WAV file is processed into 1-second chunks, and all chunks from that file
// are labeled with the same category string.
func TrainInstrumentModel(trainingSet []TrainingData) (*InstrumentModel, error) {
	if len(trainingSet) == 0 {
		return nil, fmt.Errorf("training set cannot be empty")
	}

	// Collect all feature vectors and labels
	var allFeatures []audio.FeatureVector
	var allLabels []string

	for _, example := range trainingSet {
		// Process the WAV file into 1-second chunks
		features, err := audio.ProcessWavFile(example.WavFilePath)
		if err != nil {
			return nil, fmt.Errorf("failed to process %s: %w", example.WavFilePath, err)
		}

		// All chunks from this file get the same category label
		for _, fv := range features {
			allFeatures = append(allFeatures, fv)
			allLabels = append(allLabels, example.Category)
		}
	}

	if len(allFeatures) == 0 {
		return nil, fmt.Errorf("no features extracted from training set")
	}

	// Build class mapping
	classMap := make(map[string]int)
	classIndex := 0
	for _, label := range allLabels {
		if _, exists := classMap[label]; !exists {
			classMap[label] = classIndex
			classIndex++
		}
	}

	// Create golearn DenseInstances
	// We have 33 features + 1 class attribute
	numInstances := len(allFeatures)
	numAttrs := 33 + 1 // 33 features + 1 class label

	// Create attribute specifications
	attrs := make([]base.Attribute, numAttrs)
	for i := 0; i < 33; i++ {
		attrs[i] = base.NewFloatAttribute(fmt.Sprintf("feature_%d", i))
	}
	// Class attribute (categorical)
	classAttr := base.NewCategoricalAttribute()
	for className := range classMap {
		classAttr.GetSysValFromString(className) // Register class names
	}
	attrs[33] = classAttr

	// Create instances
	instances := base.NewDenseInstances()
	specs := make([]base.AttributeSpec, numAttrs)
	for i, attr := range attrs {
		spec := instances.AddAttribute(attr)
		specs[i] = spec
	}

	// Allocate storage
	instances.Extend(numInstances)

	// Populate instances with feature data
	for i := 0; i < numInstances; i++ {
		fv := allFeatures[i]

		// Set feature values
		for j := 0; j < 33; j++ {
			instances.Set(specs[j], i, base.PackFloatToBytes(fv[j]))
		}

		// Set class label
		classLabel := allLabels[i]
		instances.Set(specs[33], i, specs[33].GetAttribute().GetSysValFromString(classLabel))
	}

	// Set the class attribute
	instances.AddClassAttribute(attrs[33])

	// Create and train k-NN classifier
	// Using k=3 as a reasonable default
	classifier := knn.NewKnnClassifier("euclidean", "linear", 3)
	classifier.Fit(instances)

	return &InstrumentModel{
		classifier: classifier,
		classes:    classMap,
	}, nil
}

// Predict classifies a single feature vector
func (m *InstrumentModel) Predict(fv audio.FeatureVector) (string, error) {
	// Create a single-instance dataset for prediction
	attrs := make([]base.Attribute, 34)
	for i := 0; i < 33; i++ {
		attrs[i] = base.NewFloatAttribute(fmt.Sprintf("feature_%d", i))
	}
	classAttr := base.NewCategoricalAttribute()
	for className := range m.classes {
		classAttr.GetSysValFromString(className)
	}
	attrs[33] = classAttr

	instances := base.NewDenseInstances()
	specs := make([]base.AttributeSpec, 34)
	for i, attr := range attrs {
		spec := instances.AddAttribute(attr)
		specs[i] = spec
	}
	instances.Extend(1)

	// Set feature values
	for j := 0; j < 33; j++ {
		instances.Set(specs[j], 0, base.PackFloatToBytes(fv[j]))
	}
	instances.AddClassAttribute(attrs[33])

	// Predict
	predictions, err := m.classifier.Predict(instances)
	if err != nil {
		return "", fmt.Errorf("prediction failed: %w", err)
	}

	// Extract prediction
	prediction := base.GetClass(predictions, 0)
	return prediction, nil
}

// PredictWavFile classifies all 1-second chunks in a WAV file and returns
// the most common predicted category
func (m *InstrumentModel) PredictWavFile(wavFilePath string) (string, error) {
	features, err := audio.ProcessWavFile(wavFilePath)
	if err != nil {
		return "", fmt.Errorf("failed to process WAV file: %w", err)
	}

	if len(features) == 0 {
		return "", fmt.Errorf("no features extracted from file")
	}

	// Count predictions for each chunk
	votes := make(map[string]int)
	for _, fv := range features {
		prediction, err := m.Predict(fv)
		if err != nil {
			return "", err
		}
		votes[prediction]++
	}

	// Return the most common prediction (majority vote)
	maxVotes := 0
	bestPrediction := ""
	for category, count := range votes {
		if count > maxVotes {
			maxVotes = count
			bestPrediction = category
		}
	}

	return bestPrediction, nil
}
