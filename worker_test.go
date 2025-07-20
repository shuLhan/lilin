// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"testing"

	"git.sr.ht/~shulhan/pakakeh.go/lib/test"
)

func TestNewWorker(t *testing.T) {
	type testCase struct {
		expServices map[string]*Service
		configDir   string
		expError    string
	}

	var listCase = []testCase{{
		configDir: `testdata/worker/withoutServiceDir/etc/lilin/`,
		expError:  `open testdata/worker/withoutServiceDir/etc/lilin/service.d: no such file or directory`,
	}, {
		configDir: `testdata/worker/readError/etc/lilin/`,
		expError:  `open testdata/worker/readError/etc/lilin/service.d/broken.cfg: no such file or directory`,
	}, {
		configDir: `testdata/etc/lilin/`,
		expServices: map[string]*Service{
			`example http`: &Service{
				Name:    `example http`,
				Type:    `http`,
				Method:  `GET`,
				Address: `http://127.0.0.1:6121/health`,
				Timeout: `5s`,
			},
			`example tcp`: &Service{
				Name:    `example tcp`,
				Type:    `tcp`,
				Address: `127.0.0.1:6122`,
				Timeout: `5s`,
			},
			`example udp`: &Service{
				Name:    `example udp`,
				Type:    `udp`,
				Address: `127.0.0.1:6123`,
				Timeout: `5s`,
			},
		},
	}}

	for _, tcase := range listCase {
		wrk, err := newWorker(tcase.configDir)
		if err != nil {
			test.Assert(t, ``, tcase.expError, err.Error())
			continue
		}
		test.Assert(t, `worker.Services`, tcase.expServices, wrk.Services)
	}
}
