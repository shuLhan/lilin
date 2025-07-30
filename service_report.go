// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

// ServiceReport contains the scan report for single service.
type ServiceReport struct {
	Name    string
	Last    ScanReport
	History []ScanReport
}
