package config

import "os"

type TemporalConfig struct {
	HostPort  string
	Namespace string
	TaskQueue string
}

func LoadTemporalConfig() TemporalConfig {
	return TemporalConfig{
		HostPort: os.Getenv("TEMPORAL_HOST"),
		Namespace: os.Getenv("TEMPORAL_NAMESPACE"),
		TaskQueue: os.Getenv("TEMPORAL_TASK_QUEUE"),
	}
}
