package version

import (
	"runtime"
	"time"
)

const (
	// APIVersion is the current API version
	APIVersion = "v1"

	// AlgoVersion is the watermark algorithm version
	AlgoVersion = "dct_qim_v1"

	// PayloadVersion is the payload format version
	PayloadVersion = "WM1"

	// TenantID is the fixed tenant ID for POC
	TenantID = "t_local"
)

var (
	// Build information (set via ldflags)
	Version   = "dev"
	GitCommit = "unknown"
	BuildTime = "unknown"

	// Runtime information
	GoVersion = runtime.Version()

	startTime = time.Now()
)

// Info contains version and build information
type Info struct {
	Version     string    `json:"version"`
	GitCommit   string    `json:"git_commit"`
	BuildTime   string    `json:"build_time"`
	GoVersion   string    `json:"go_version"`
	APIVersion  string    `json:"api_version"`
	AlgoVersion string    `json:"algo_version"`
	StartTime   time.Time `json:"start_time"`
	Uptime      string    `json:"uptime"`
}

// GetInfo returns version and build information
func GetInfo() Info {
	return Info{
		Version:     Version,
		GitCommit:   GitCommit,
		BuildTime:   BuildTime,
		GoVersion:   GoVersion,
		APIVersion:  APIVersion,
		AlgoVersion: AlgoVersion,
		StartTime:   startTime,
		Uptime:      time.Since(startTime).String(),
	}
}
