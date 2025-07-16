// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"fmt"
	"net/url"
	"time"
)

const defTimeout = 5 * time.Second

// ClientOptions options for client.
type ClientOptions struct {
	serverURL *url.URL

	// ServerURL define the full URL of Lilin server.
	ServerURL string

	// Timeout for server connection, default to 5 seconds.
	Timeout time.Duration
}

// init validate and initialize the options.`
func (opts *ClientOptions) init() (err error) {
	var logp = `init`

	if opts.ServerURL == `` {
		return fmt.Errorf(`%s: missing ServerURL`, logp)
	}

	opts.serverURL, err = url.Parse(opts.ServerURL)
	if err != nil {
		return fmt.Errorf(`%s: %s`, logp, err)
	}

	if opts.Timeout == 0 {
		opts.Timeout = defTimeout
	}
	return nil
}
