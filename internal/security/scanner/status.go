package scanner

import "os/exec"

// A valid report and a completed process are both required for a verdict.
func reportStatus(runErr, parseErr, contextErr error, findings int) string {
	if parseErr != nil || contextErr != nil {
		return "error"
	}
	if runErr != nil {
		exit, ok := runErr.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || findings == 0 {
			return "error"
		}
	}
	if findings > 0 {
		return "failed"
	}
	return "passed"
}
