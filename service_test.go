// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin_test

import (
	"testing"

	"git.sr.ht/~shulhan/lilin"
	"git.sr.ht/~shulhan/lilin/internal"
	"git.sr.ht/~shulhan/pakakeh.go/lib/test"
)

func TestServiceStart_HTTP(t *testing.T) {
	type testCase struct {
		expReport lilin.ScanReport
		cfg       lilin.ServiceConfig
	}

	var listCase = []testCase{{
		cfg: lilin.ServiceConfig{
			ID:      `http_service`,
			Address: `http://` + dummyHTTPAddress + `/health`,
		},
		expReport: lilin.ScanReport{
			ID:      `http_service`,
			At:      internal.Now(),
			Success: true,
		},
	}}

	var reportq = make(chan lilin.ScanReport, 1)
	for _, tcase := range listCase {
		svc, err := lilin.NewService(tcase.cfg)
		if err != nil {
			t.Fatal(err)
		}

		go svc.Start(reportq)
		var gotReport = <-reportq
		svc.Stop()

		test.Assert(t, `Scan`, tcase.expReport, gotReport)
	}
}
