// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"os"
	"testing"
	"time"

	"git.sr.ht/~shulhan/pakakeh.go/lib/test"
)

func TestServiceReport_Store(t *testing.T) {
	var serverOpts = ServerOptions{
		BaseDir: `testdata`,
	}
	var err = serverOpts.init()
	if err != nil {
		t.Fatal(err)
	}

	var svcReport *ServiceReport
	svcReport, err = NewServiceReport(serverOpts, `testStore`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Remove(svcReport.logPath)
	})

	var x int64
	for x = 1; x <= historyMax+1; x++ {
		svcReport.Store(ScanReport{At: time.Unix(x, 0)})
	}
	test.Assert(t, `len(History)`, historyKeepSize, len(svcReport.History))
	test.Assert(t, `cap(History)`, historyMax, cap(svcReport.History))

	var expAtUnix int64 = int64(historyKeepSize + 1)
	var gotAtUnix = svcReport.History[0].At.Unix()
	test.Assert(t, `History[0].At`, expAtUnix, gotAtUnix)

	expAtUnix = int64(historyMax) + 1
	var lastIdx = len(svcReport.History) - 1
	gotAtUnix = svcReport.History[lastIdx].At.Unix()
	test.Assert(t, `History[last].At`, expAtUnix, gotAtUnix)
}
