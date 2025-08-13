// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import "time"

// ScanReport contains the result of scanning service.
type ScanReport struct {
	Name string

	// The time when the scan started.
	At time.Time

	// The error message when scanned failed.
	Error string

	// Success is true if service available.
	Success bool
}

func (report *ScanReport) toCSV() (record []string) {
	record = append(record, report.At.String())
	if report.Success {
		record = append(record, "true")
	} else {
		record = append(record, "false")
	}
	record = append(record, report.Error)
	return record
}
