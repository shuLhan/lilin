// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"

	"git.sr.ht/~shulhan/pakakeh.go/lib/ini"
)

// ServerConfig define the options for Lilin Server.
type ServerConfig struct {
	downTmpl *template.Template
	upTmpl   *template.Template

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

	DownTemplate string `ini:"default::down_template"`
	UpTemplate   string `ini:"default::up_template"`

	Title string `ini:"server::title"`

	// The address to listen for HTTP server and APIs.
	Address string `ini:"server::address"`

	Notifs []*NotifConfig `ini:"notif"`

	// IsDevelopment run the server in development mode with direct access
	// to file system in _www instead of using [embed.FS].
	IsDevelopment bool
}

// init initialize the server by reading the configuration from
// [ServerConfig.BaseDir]/etc/lilin/lilin.cfg.
func (cfg *ServerConfig) init() (err error) {
	var logp = `init`

	if cfg.BaseDir == `` {
		cfg.BaseDir = `/`
	}

	cfg.configDir = filepath.Join(cfg.BaseDir, `etc`, `lilin`)
	cfg.configServiceDir = filepath.Join(cfg.configDir, `service.d`)
	cfg.logServiceDir = filepath.Join(cfg.BaseDir, `var`, `log`, `lilin`, `service.d`)

	err = os.MkdirAll(cfg.logServiceDir, 0700)
	if err != nil {
		return fmt.Errorf(`%s: %w`, logp, err)
	}

	// Load main configuration.

	var fileCfg = filepath.Join(cfg.configDir, `lilin.cfg`)
	_, err = os.Stat(fileCfg)
	if err != nil {
		return nil
	}

	var rawconf []byte
	rawconf, err = os.ReadFile(fileCfg)
	if err != nil {
		return fmt.Errorf(`%s: %w`, logp, err)
	}
	err = ini.Unmarshal(rawconf, cfg)
	if err != nil {
		return fmt.Errorf(`%s: %w`, logp, err)
	}

	if cfg.Address == `` {
		cfg.Address = defAddress
	}

	if cfg.DownTemplate == `` {
		cfg.DownTemplate = defaultDownTemplate
	}
	cfg.downTmpl = template.New(`down`)
	cfg.downTmpl, err = cfg.downTmpl.Parse(cfg.DownTemplate)
	if err != nil {
		return fmt.Errorf(`%s: failed to parse down_template: %s`, logp, err)
	}

	if cfg.UpTemplate == `` {
		cfg.UpTemplate = defaultUpTemplate
	}
	cfg.upTmpl = template.New(`up`)
	cfg.upTmpl, err = cfg.upTmpl.Parse(cfg.DownTemplate)
	if err != nil {
		return fmt.Errorf(`%s: failed to parse down_template: %s`, logp, err)
	}

	for _, notifConfig := range cfg.Notifs {
		err = notifConfig.init(cfg)
		if err != nil {
			return fmt.Errorf(`%s: %w`, logp, err)
		}
	}

	return nil
}
