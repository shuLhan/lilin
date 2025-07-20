// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

type Service struct {
	Name    string
	Type    string `ini:"::type"`
	Method  string `ini:"::method"`
	Address string `ini:"::address"`
	Timeout string `ini:"::timeout"`
}
