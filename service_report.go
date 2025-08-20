// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// historyKeepSize maximum report to keep in history.
const historyKeepSize = 120

// historyMax limit of history before its being purged to historyKeepSize.
const historyMax = historyKeepSize * 2

// ServiceReport contains the scan report for single service.
type ServiceReport struct {
	logf    *os.File
	writer  *csv.Writer
	logPath string

	Name    string
	Last    ScanReport
	History []ScanReport
}

func NewServiceReport(cfg ServerConfig, name string) (
	svcReport *ServiceReport, err error,
) {
	var logp = `NewServiceReport`

	svcReport = &ServiceReport{
		logPath: filepath.Join(cfg.logServiceDir, name+`.log`),
		Name:    name,
		History: make([]ScanReport, 0, historyMax),
	}

	svcReport.logf, err = os.OpenFile(svcReport.logPath,
		os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0600)
	if err != nil {
		return nil, fmt.Errorf(`%s: %w`, logp, err)
	}

	svcReport.writer = csv.NewWriter(svcReport.logf)

	return svcReport, nil
}

// Close release any resources opened by report.
func (svcReport *ServiceReport) Close() (err error) {
	svcReport.writer.Flush()
	err = svcReport.logf.Close()
	if err != nil {
		return fmt.Errorf(`Close: %w`, err)
	}
	return nil
}

func (svcReport *ServiceReport) Store(scanReport ScanReport) {
	var record = scanReport.toCSV()
	log.Printf(`Store: %v`, record)
	var err = svcReport.writer.Write(record)
	if err != nil {
		log.Printf(`Store: %s`, err)
	}

	svcReport.Last = scanReport
	svcReport.History = append(svcReport.History, scanReport)
	if len(svcReport.History) == historyMax {
		svcReport.writer.Flush()
		var start = len(svcReport.History) - historyKeepSize
		copy(svcReport.History, svcReport.History[start:])
		svcReport.History = svcReport.History[:historyKeepSize-1]
	}
}
