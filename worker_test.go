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
		serverOpts  ServerOptions
	}

	var listCase = []testCase{{
		serverOpts: ServerOptions{
			BaseDir: `testdata/worker/withoutServiceDir/`,
		},
		expError: `open testdata/worker/withoutServiceDir/etc/lilin/service.d: no such file or directory`,
	}, {
		serverOpts: ServerOptions{
			BaseDir: `testdata/worker/readError/`,
		},
		expError: `open testdata/worker/readError/etc/lilin/service.d/broken.cfg: no such file or directory`,
	}, {
		serverOpts: ServerOptions{
			BaseDir: `testdata/`,
		},
		expServices: map[string]*Service{
			`example http`: &Service{
				opts: ServiceOptions{
					scanURL: &url.URL{
						Scheme: `http`,
						Host:   `127.0.0.1:6121`,
						Path:   `/health`,
					},
					Name:       `example http`,
					HTTPMethod: `GET`,
					Address:    `http://127.0.0.1:6121/health`,
					Timeout:    `5s`,
					timeout:    5 * time.Second,
					interval:   defInterval,
				},
			},
			`example tcp`: &Service{
				opts: ServiceOptions{
					scanURL: &url.URL{
						Scheme: `tcp`,
						Host:   `127.0.0.1:6122`,
					},
					Name:     `example tcp`,
					Address:  `tcp://127.0.0.1:6122`,
					Timeout:  `5s`,
					timeout:  5 * time.Second,
					interval: defInterval,
				},
			},
			`example udp`: &Service{
				opts: ServiceOptions{
					scanURL: &url.URL{
						Scheme: `udp`,
						Host:   `127.0.0.1:6123`,
					},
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
		err := tcase.serverOpts.init()
		if err != nil {
			t.Fatal(err)
		}

		wrk, err := newWorker(tcase.serverOpts)
		if err != nil {
			test.Assert(t, ``, tcase.expError, err.Error())
			continue
		}
		test.Assert(t, `worker.Services`, tcase.expServices, wrk.Services)
	}
}
