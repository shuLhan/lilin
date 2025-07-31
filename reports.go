// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import "sync"

const failKeepSize = 600
const failMax = failKeepSize + (failKeepSize / 3)

// Reports contains the report for all services.
type Reports struct {
	Services map[string]*ServiceReport
	Title    string
	Fail     []ScanReport
	sync.Mutex
}

// Store the service scan report.
func (reports *Reports) Store(scanReport ScanReport) {
	reports.Lock()
	var svcReport = reports.Services[scanReport.Name]
	svcReport.Store(scanReport)
	if !scanReport.Success {
		reports.Fail = append(reports.Fail, scanReport)
		if len(reports.Fail) >= failMax {
			var start = len(reports.Fail) - failKeepSize
			copy(reports.Fail, reports.Fail[start:])
			reports.Fail = reports.Fail[:failKeepSize-1]
		}
	}
	reports.Unlock()
}
