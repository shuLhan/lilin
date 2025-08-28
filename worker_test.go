// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"net/url"
	"testing"
	"time"

	"git.sr.ht/~shulhan/pakakeh.go/lib/test"
)

func TestNewWorker(t *testing.T) {
	type testCase struct {
		expServices map[string]*Service
		expError    string
		serverCfg   ServerConfig
	}

	var listCase = []testCase{{
		serverCfg: ServerConfig{
			BaseDir: `testdata/worker/withoutServiceDir/`,
		},
		expError: `open testdata/worker/withoutServiceDir/etc/lilin/service.d: no such file or directory`,
	}, {
		serverCfg: ServerConfig{
			BaseDir: `testdata/worker/readError/`,
		},
		expError: `open testdata/worker/readError/etc/lilin/service.d/broken.cfg: no such file or directory`,
	}, {
		serverCfg: ServerConfig{
			BaseDir: `testdata/`,
		},
		expServices: map[string]*Service{
			`http`: &Service{
				cfg: ServiceConfig{
					scanURL: &url.URL{
						Scheme: `http`,
						Host:   `127.0.0.1:6121`,
						Path:   `/health`,
					},
					ID:         `http`,
					Name:       `example http`,
					HTTPMethod: `GET`,
					Address:    `http://127.0.0.1:6121/health`,
					Timeout:    `5s`,
					timeout:    5 * time.Second,
					interval:   defInterval,
				},
			},
			`tcp`: &Service{
				cfg: ServiceConfig{
					scanURL: &url.URL{
						Scheme: `tcp`,
						Host:   `127.0.0.1:6122`,
					},
					ID:       `tcp`,
					Name:     `example tcp`,
					Address:  `tcp://127.0.0.1:6122`,
					Timeout:  `5s`,
					timeout:  5 * time.Second,
					interval: defInterval,
				},
			},
			`udp`: &Service{
				cfg: ServiceConfig{
					scanURL: &url.URL{
						Scheme: `udp`,
						Host:   `127.0.0.1:6123`,
					},
					ID:       `udp`,
					Name:     `example udp`,
					Address:  `udp://127.0.0.1:6123`,
					Timeout:  `5s`,
					timeout:  5 * time.Second,
					interval: defInterval,
				},
			},
		},
	}}

	for _, tcase := range listCase {
		err := tcase.serverCfg.init()
		if err != nil {
			t.Fatal(err)
		}

		wrk, err := newWorker(tcase.serverCfg)
		if err != nil {
			test.Assert(t, ``, tcase.expError, err.Error())
			continue
		}
		test.Assert(t, `worker.Services`, tcase.expServices, wrk.Services)
	}
}

func TestWorker_pushNotifMattermost(t *testing.T) {
	var serverCfg = &ServerConfig{
		BaseDir: `testdata/worker/pushNotifMattermost`,
	}

	var err = serverCfg.init()
	if err != nil {
		t.Fatal(err)
	}

	var notifCfgMattermost = serverCfg.Notifs[0]

	var wrk *worker
	wrk, err = newWorker(*serverCfg)
	if err != nil {
		t.Fatal(err)
	}

	var scanReport = &ScanReport{
		ID:    `dummy_http`,
		Error: `503 internal server error`,
	}
	wrk.pushNotifMattermost(notifCfgMattermost, scanReport)

	var gotRequestBody = <-dhs.reqbodyq
	var expRequestBody = `{"channel":"test_webhook","text":"Service dummy_http is down: 503 internal server error"}`
	test.Assert(t, `request body`, expRequestBody, string(gotRequestBody))
}
