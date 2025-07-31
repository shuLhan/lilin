// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

// Reports contains the report for all services.
type Reports struct {
	Services map[string]*ServiceReport
	Title    string
}
