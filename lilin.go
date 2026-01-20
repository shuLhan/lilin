// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"embed"
	"time"
)

// Version latest released version.
const Version = `0.2.0`

// defTimeout define default timeout for service and client connection.
const defTimeout = 5 * time.Second

// defAddress default server address.
const defAddress = `127.0.0.1:14507`

const defaultDownTemplate = `Service {{.ID}} is down: {{.Error}}`
const defaultUpTemplate = `Service {{.ID}} is alive!`

//go:embed _www
var wwwFS embed.FS
