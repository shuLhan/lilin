// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"git.sr.ht/~shulhan/lilin/internal"
)

type Service struct {
	httpConn *http.Client
	dialer   *net.Dialer
	ticker   *time.Ticker
	cfg      ServiceConfig
	isReady  bool
}

// NewService create and initialize the connection to service.
func NewService(cfg ServiceConfig) (svc *Service, err error) {
	svc = &Service{
		cfg: cfg,
	}
	err = svc.cfg.init()
	if err != nil {
		return nil, fmt.Errorf(`NewService: %w`, err)
	}
	return svc, nil
}

// Scan the service for availability.
func (svc *Service) Scan() (report ScanReport) {
	var err error

	report.Name = svc.cfg.Name
	report.At = internal.Now()
	if !svc.isReady {
		err = svc.connect()
		if err != nil {
			report.Error = err.Error()
			return report
		}
	}

	switch svc.cfg.scanURL.Scheme {
	case serviceKindHTTP, serviceKindHTTPS:
		var req = &http.Request{
			Method: svc.cfg.HTTPMethod,
			URL:    svc.cfg.scanURL,
		}
		var httpResp *http.Response
		httpResp, err = svc.httpConn.Do(req)
		if err != nil {
			report.Error = err.Error()
			return report
		}
		if httpResp.StatusCode != 200 {
			report.Error = httpResp.Status
			return report
		}

	case serviceKindTCP, serviceKindUDP:
		var conn net.Conn
		conn, err = svc.dialer.Dial(svc.cfg.scanURL.Scheme, svc.cfg.scanURL.Host)
		if err != nil {
			report.Error = err.Error()
			return report
		}
		err = conn.Close()
		if err != nil {
			log.Printf(`Scan: Close: %s`, err)
		}
	}
	report.Success = true
	return report
}

// Start scanning periodically and send the report to reportq.
func (svc *Service) Start(reportq chan<- ScanReport) {
	svc.ticker = time.NewTicker(svc.cfg.interval)

	reportq <- svc.Scan()

	for {
		_, ok := <-svc.ticker.C
		if !ok {
			log.Printf("Service: %s not ok", svc.cfg.Name)
			return
		}
		reportq <- svc.Scan()
	}
}

// Stop the periodic scanning.
func (svc *Service) Stop() {
	svc.ticker.Stop()
}

func (svc *Service) connect() (err error) {
	switch svc.cfg.scanURL.Scheme {
	case serviceKindHTTP, serviceKindHTTPS:
		svc.httpConn = &http.Client{
			Timeout: svc.cfg.timeout,
		}

	case serviceKindTCP, serviceKindUDP:
		svc.dialer = &net.Dialer{
			Timeout: svc.cfg.timeout,
		}
	}
	svc.isReady = true
	return nil
}
