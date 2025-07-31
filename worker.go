// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"git.sr.ht/~shulhan/pakakeh.go/lib/ini"
)

// worker contains the report of all services.
type worker struct {
	// Internal service status, where key is service name.
	Services map[string]*Service `ini:"service"`

	reportq chan ScanReport

	Reports      Reports
	reportsMutex sync.Mutex
}

func newWorker(configDir string) (wrk *worker, err error) {
	wrk = &worker{
		Services: make(map[string]*Service),
	}

	err = wrk.loadServiceDir(configDir)
	if err != nil {
		return nil, err
	}

	wrk.Reports = Reports{
		Services: make(map[string]*ServiceReport, len(wrk.Services)),
	}
	for name := range wrk.Services {
		wrk.Reports.Services[name] = &ServiceReport{
			Name: name,
		}
	}
	return wrk, nil
}

type serviceConfigs struct {
	Options map[string]ServiceOptions `ini:"service"`
}

// loadServiceDir Load all the service configurations.
func (wrk *worker) loadServiceDir(configDir string) (err error) {
	var serviceDir = filepath.Join(configDir, `service.d`)

	var listde []os.DirEntry
	listde, err = os.ReadDir(serviceDir)
	if err != nil {
		return err
	}

	var svcConfigs serviceConfigs
	var de os.DirEntry
	for _, de = range listde {
		if de.IsDir() {
			continue
		}
		var name = de.Name()
		if name[0] == '.' {
			// Exclude hidden file.
			continue
		}
		if !strings.HasSuffix(name, `.cfg`) {
			continue
		}

		var serviceCfg = filepath.Join(serviceDir, name)
		var rawcfg []byte

		rawcfg, err = os.ReadFile(serviceCfg)
		if err != nil {
			return err
		}

		err = ini.Unmarshal(rawcfg, &svcConfigs)
		if err != nil {
			return err
		}
	}
	var svc *Service
	for name, svcOpts := range svcConfigs.Options {
		svcOpts.Name = name
		svc, err = NewService(svcOpts)
		if err != nil {
			return err
		}
		wrk.Services[name] = svc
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

		wrk.reportsMutex.Lock()
		var svcReport = wrk.Reports.Services[scanReport.Name]
		svcReport.Last = scanReport
		svcReport.History = append(svcReport.History, scanReport)
		wrk.reportsMutex.Unlock()

		updateq <- struct{}{}
	}
}

func (wrk *worker) stop() {
	close(wrk.reportq)

	var svc *Service
	for _, svc = range wrk.Services {
		svc.Stop()
	}
}
