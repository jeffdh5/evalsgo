package evalsgo

import "time"

// SetPollInterval sets the delay between two operation polls for a test and
// returns a func that restores it. Test-only.
func SetPollInterval(d time.Duration) (restore func()) {
	old := pollInterval
	pollInterval = d
	return func() { pollInterval = old }
}

// SetHarborImportTimeout sets the Harbor import wait limit of Runs.Create
// for a test and returns a func that restores it. Test-only.
func SetHarborImportTimeout(d time.Duration) (restore func()) {
	old := harborImportTimeout
	harborImportTimeout = d
	return func() { harborImportTimeout = old }
}
