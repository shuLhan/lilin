// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"embed"
	"time"
)

// defTimeout define default timeout for service and client connection.
const defTimeout = 5 * time.Second

//go:embed _www
var wwwFS embed.FS
