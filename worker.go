// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"git.sr.ht/~shulhan/pakakeh.go/lib/ini"
)

// worker contains the report of all services.
type worker struct {
	// Internal service status, where key is service name.
	Services map[string]*Service `ini:"service"`
	sync.Mutex
}

func newWorker(configDir string) (wrk *worker, err error) {
	wrk = &worker{
		Services: make(map[string]*Service),
	}
	err = wrk.loadServiceDir(configDir)
	if err != nil {
		return nil, err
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

// summary return all services status ordered by name.
func (wrk *worker) summary() (list []Service) {
	wrk.Lock()
	var keys = slices.Sorted(maps.Keys(wrk.Services))
	for _, name := range keys {
		list = append(list, *wrk.Services[name])
	}
	wrk.Unlock()
	return list
}
