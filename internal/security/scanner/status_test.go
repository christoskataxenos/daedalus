package scanner

import (
	"errors"
	"testing"
)

func TestReportStatus(t *testing.T) {
	err := errors.New("fixture")
	for _, tc := range []struct {
		name               string
		run, parse, cancel error
		count              int
		want               string
	}{
		{"empty valid report", nil, nil, nil, 0, "passed"},
		{"finding", nil, nil, nil, 1, "failed"},
		{"invalid report", nil, err, nil, 0, "error"},
		{"partial report", nil, err, nil, 1, "error"},
		{"cancelled", nil, nil, err, 0, "error"},
		{"unavailable", err, nil, nil, 0, "error"},
	} {
		if got := reportStatus(tc.run, tc.parse, tc.cancel, tc.count); got != tc.want {
			t.Errorf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}
}
