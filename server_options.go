// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"fmt"
	"os"
	"path/filepath"

	"git.sr.ht/~shulhan/pakakeh.go/lib/ini"
)

// ServerOptions define the options for Lilin Server.
type ServerOptions struct {
	// BaseDir define the base directory for running the server, default
	// to "/".
	// Its affect where to read the configuration, storing states, and
	// logs.
	BaseDir string

	// The BaseDir + "/etc/lilin/".
	configDir string

	// The BaseDir + "/etc/lilin/service.d/".
	configServiceDir string

	// The BaseDir + "/var/log/lilin/service.d/".
	logServiceDir string

	// The address to listen for HTTP server and APIs.
	Address string `ini:"server::address"`

	// IsDevelopment run the server in development mode with direct access
	// to file system in _www instead of using [embed.FS].
	IsDevelopment bool
}

// init initialize the server by reading the configuration from
// [ServerOptions.BaseDir]/etc/lilin/lilin.cfg.
func (opts *ServerOptions) init() (err error) {
	var logp = `init`

	if opts.BaseDir == `` {
		opts.BaseDir = `/`
	}

	opts.configDir = filepath.Join(opts.BaseDir, `etc`, `lilin`)
	opts.configServiceDir = filepath.Join(opts.configDir, `service.d`)
	opts.logServiceDir = filepath.Join(opts.BaseDir, `var`, `log`, `lilin`, `service.d`)

	err = os.MkdirAll(opts.logServiceDir, 0700)
	if err != nil {
		return fmt.Errorf(`%s: %w`, logp, err)
	}

	// Load main configuration.

	var cfg = filepath.Join(opts.configDir, `lilin.cfg`)
	_, err = os.Stat(cfg)
	if err != nil {
		return nil
	}

	var rawconf []byte
	rawconf, err = os.ReadFile(cfg)
	if err != nil {
		return fmt.Errorf(`%s: %w`, logp, err)
	}
	err = ini.Unmarshal(rawconf, opts)
	if err != nil {
		return fmt.Errorf(`%s: %w`, logp, err)
	}

	if opts.Address == `` {
		opts.Address = defAddress
	}

	return nil
}
