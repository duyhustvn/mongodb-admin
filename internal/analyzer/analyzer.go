package analyzer

import (
	"go.uber.org/zap"

	"github.com/duydinhle/mongo-repl-admin/internal/config"
)

// DefaultAnalyzer is the standard stateless implementation of Analyzer.
type DefaultAnalyzer struct {
	thresholds config.ThresholdConfig
	logger     *zap.Logger
}

// New creates a DefaultAnalyzer with the given threshold configuration.
func New(thresholds config.ThresholdConfig, logger *zap.Logger) *DefaultAnalyzer {
	return &DefaultAnalyzer{thresholds: thresholds, logger: logger}
}
