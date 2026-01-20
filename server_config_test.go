// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"net/url"
	"testing"

	"git.sr.ht/~shulhan/pakakeh.go/lib/test"
)

func TestServerConfig_init(t *testing.T) {
	type testCase struct {
		baseDir string
		exp     ServerConfig
	}

	var remoteURL12000 *url.URL
	var remoteURL12001 *url.URL
	var err error

	remoteURL12000, err = url.Parse(`http://127.0.0.1:12000`)
	if err != nil {
		t.Fatal(err)
	}
	remoteURL12001, err = url.Parse(`http://127.0.0.1:12001`)
	if err != nil {
		t.Fatal(err)
	}

	var listCase = []testCase{{
		baseDir: `testdata/server_config/ok/`,
		exp: ServerConfig{
			BaseDir:          `testdata/server_config/ok/`,
			configDir:        `testdata/server_config/ok/etc/lilin`,
			configServiceDir: `testdata/server_config/ok/etc/lilin/service.d`,
			logServiceDir:    `testdata/server_config/ok/var/log/lilin/service.d`,
			Address:          `127.0.0.1:12121`,
			DownTemplate:     defaultDownTemplate,
			UpTemplate:       defaultUpTemplate,
			Notifs: []*NotifConfig{{
				Kind:         `mattermost`,
				RemoteURL:    `http://127.0.0.1:12000`,
				Channel:      `chan_1`,
				UpTemplate:   `Service {{.ID}} is up again!`,
				DownTemplate: `Service {{.ID}} is down: {{.Error}}`,
				remoteURL:    remoteURL12000,
			}, {
				Kind:         `mattermost`,
				RemoteURL:    `http://127.0.0.1:12001`,
				Channel:      `chan_2`,
				UpTemplate:   `Service {{.ID}} is alive!`,
				DownTemplate: `Service {{.ID}} is down: {{.Error}}`,
				remoteURL:    remoteURL12001,
			}, {
				Kind:      `smtp`,
				RemoteURL: `smtps://127.0.0.1:4650`,
				User:      `john.doe@example.local`,
				Password:  `dummy`,
				Recipient: []string{
					`jane@example.local`,
					`kent@example.local`,
				},
				UpTemplate:   `Service {{.ID}} is alive!`,
				DownTemplate: `Service {{.ID}} is down: {{.Error}}`,
			}},
		},
	}}

	for _, tcase := range listCase {
		var cfg = ServerConfig{
			BaseDir: tcase.baseDir,
		}

		var err = cfg.init()
		if err != nil {
			t.Fatal(err)
		}

		if cfg.upTmpl == nil {
			t.Fatal(`ServerConfig: got nil on upTmpl, want not-nil`)
		}
		if cfg.downTmpl == nil {
			t.Fatal(`ServerConfig: got nil on downTmpl, want not-nil`)
		}
		cfg.upTmpl = nil
		cfg.downTmpl = nil

		for x, notifCfg := range cfg.Notifs {
			if notifCfg.upTmpl == nil {
				t.Fatalf(`ServerConfig.Notifs #%d: upTmpl is nil`, x)
			}
			if notifCfg.downTmpl == nil {
				t.Fatalf(`ServerConfig.Notifs #%d: downTmpl is nil`, x)
			}
			notifCfg.upTmpl = nil
			notifCfg.downTmpl = nil
		}

		test.Assert(t, tcase.baseDir, tcase.exp, cfg)
	}
}
