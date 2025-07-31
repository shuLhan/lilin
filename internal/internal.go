// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package internal

import "time"

// Now return the current time.
var Now = func() time.Time {
	return time.Now().UTC().Round(time.Second)
}
