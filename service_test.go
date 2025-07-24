// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin_test

import (
	"testing"

	"git.sr.ht/~shulhan/lilin"
	"git.sr.ht/~shulhan/lilin/internal"
	"git.sr.ht/~shulhan/pakakeh.go/lib/test"
)

func TestServiceScan_HTTP(t *testing.T) {
	type testCase struct {
		opts      lilin.ServiceOptions
		expReport lilin.ScanReport
	}

	var listCase = []testCase{{
		opts: lilin.ServiceOptions{
			Name:    `http_service`,
			Address: `http://` + dummyHTTPAddress + `/health`,
		},
		expReport: lilin.ScanReport{
			At:      internal.Now(),
			Success: true,
		},
	}}

	for _, tcase := range listCase {
		svc, err := lilin.NewService(tcase.opts)
		if err != nil {
			t.Fatal(err)
		}

		var gotReport = svc.Scan()

		test.Assert(t, `Scan`, tcase.expReport, gotReport)
	}
}
