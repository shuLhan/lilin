// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"git.sr.ht/~shulhan/pakakeh.go/lib/ini"
)

// worker contains the report of all services.
type worker struct {
	// Internal service status, where key is service name.
	Services map[string]*Service `ini:"service"`

	reportq chan ScanReport

	Reports Reports
}

func newWorker(cfg ServerConfig) (wrk *worker, err error) {
	wrk = &worker{
		Services: make(map[string]*Service),
	}

	err = wrk.loadServiceDir(cfg)
	if err != nil {
		return nil, err
	}

	wrk.Reports = Reports{
		Services: make(map[string]*ServiceReport, len(wrk.Services)),
	}
	for id := range wrk.Services {
		wrk.Reports.Services[id], err = NewServiceReport(id, cfg)
		if err != nil {
			return nil, err
		}
	}
	return wrk, nil
}

type serviceConfigs struct {
	Config map[string]ServiceConfig `ini:"service"`
}

// loadServiceDir Load all the service configurations.
func (wrk *worker) loadServiceDir(cfg ServerConfig) (err error) {
	var listde []os.DirEntry
	listde, err = os.ReadDir(cfg.configServiceDir)
	if err != nil {
		return err
	}

	var de os.DirEntry
	var extCfg = `.cfg`
	for _, de = range listde {
		if de.IsDir() {
			continue
		}
		var fileName = de.Name()
		if fileName[0] == '.' {
			// Exclude hidden file.
			continue
		}
		if !strings.HasSuffix(fileName, extCfg) {
			continue
		}

		var serviceCfg = filepath.Join(cfg.configServiceDir, fileName)
		var rawcfg []byte

		rawcfg, err = os.ReadFile(serviceCfg)
		if err != nil {
			return err
		}

		var svcConfig ServiceConfig
		err = ini.Unmarshal(rawcfg, &svcConfig)
		if err != nil {
			return err
		}
		svcConfig.ID = strings.TrimSuffix(fileName, extCfg)

		var svc *Service
		svc, err = NewService(svcConfig)
		if err != nil {
			return err
		}
		wrk.Services[svcConfig.ID] = svc
	}
	return nil
}

// start run all the services scanner in the background and consume the report
// from it through channel.
// Once new report coming, notify the upstream through the passed channel.
func (wrk *worker) start(updateq chan<- struct{}) {
	wrk.reportq = make(chan ScanReport, len(wrk.Services)+1)

	var svc *Service
	for _, svc = range wrk.Services {
		go svc.Start(wrk.reportq)
	}

	var scanReport ScanReport
	var ok bool
	for {
		scanReport, ok = <-wrk.reportq
		if !ok {
			break
		}
		wrk.Reports.Store(scanReport)
		updateq <- struct{}{}
	}
}

func (wrk *worker) stop() {
	close(wrk.reportq)

	var svc *Service
	for _, svc = range wrk.Services {
		svc.Stop()
	}

	var svcReport *ServiceReport
	var err error
	for _, svcReport = range wrk.Reports.Services {
		err = svcReport.Close()
		if err != nil {
			log.Printf(`worker: stop: %s`, err)
		}
	}
}
