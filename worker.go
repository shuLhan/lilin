// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"git.sr.ht/~shulhan/pakakeh.go/lib/email"
	"git.sr.ht/~shulhan/pakakeh.go/lib/ini"
	"git.sr.ht/~shulhan/pakakeh.go/lib/smtp"
)

// worker contains the report of all services.
type worker struct {
	// httpc client for notification for kind is mattermost.
	httpc *http.Client

	cfg ServerConfig

	// Internal service status, where key is service name.
	Services map[string]*Service `ini:"service"`

	reportq chan ScanReport

	// notifq contains queue for notification.
	notifq chan ScanReport

	Reports Reports
}

type mattermostWebhook struct {
	Channel string `json:"channel"`
	Text    string `json:"text"`
}

func newWorker(cfg ServerConfig) (wrk *worker, err error) {
	wrk = &worker{
		cfg:      cfg,
		Services: make(map[string]*Service),
	}

	err = wrk.loadServiceDir(cfg)
	if err != nil {
		return nil, err
	}

	wrk.Reports = Reports{
		Title:    cfg.Title,
		Services: make(map[string]*ServiceReport, len(wrk.Services)),
	}
	for id := range wrk.Services {
		wrk.Reports.Services[id], err = NewServiceReport(id, cfg)
		if err != nil {
			return nil, err
		}
	}

	for _, notifConfig := range cfg.Notifs {
		switch notifConfig.Kind {
		case notifKindMattermost:
			wrk.httpc = &http.Client{
				Timeout: 10 * time.Second,
			}
		}
	}

	return wrk, nil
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
	wrk.notifq = make(chan ScanReport, len(wrk.Services)+1)

	var svc *Service
	for _, svc = range wrk.Services {
		go svc.Start(wrk.reportq, wrk.notifq)
	}

	go wrk.handlePushNotif()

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
	close(wrk.notifq)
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

// handlePushNotif consume the failed ScanReport from notifq to be forwarded
// to the all notification defined in NotifConfig.
func (wrk *worker) handlePushNotif() {
	for scanReport := range wrk.notifq {
		for _, notifConfig := range wrk.cfg.Notifs {
			switch notifConfig.Kind {
			case notifKindMattermost:
				wrk.pushNotifMattermost(notifConfig, &scanReport)
			case notifKindSMTP:
				wrk.pushNotifSMTP(notifConfig, &scanReport)
			}
		}
	}
}

func (wrk *worker) pushNotifMattermost(
	notifConfig *NotifConfig,
	scanReport *ScanReport,
) {
	var logp = `pushNotifMattermost`
	var text strings.Builder
	var err error
	if scanReport.Success {
		err = notifConfig.upTmpl.Execute(&text, scanReport)
		if err != nil {
			log.Printf(`%s: %s`, logp, err)
			return
		}
	} else {
		err = notifConfig.downTmpl.Execute(&text, scanReport)
		if err != nil {
			log.Printf(`%s: %s`, logp, err)
			return
		}
	}

	var msg = mattermostWebhook{
		Channel: notifConfig.Channel,
		Text:    text.String(),
	}
	var body []byte
	body, err = json.Marshal(&msg)
	if err != nil {
		log.Printf(`%s: %s`, logp, err)
		return
	}

	var req = &http.Request{
		Method: http.MethodPost,
		URL:    notifConfig.remoteURL,
		Header: http.Header{
			`Content-Type`: []string{
				`application/json`,
			},
		},
		Body: io.NopCloser(bytes.NewReader(body)),
	}

	var resp *http.Response
	resp, err = wrk.httpc.Do(req)
	if err != nil {
		log.Printf(`%s: %s`, logp, err)
		return
	}

	if resp.StatusCode == 200 {
		log.Printf(`%s: send %q`, logp, body)
		return
	}

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		log.Printf(`%s: %s`, logp, err)
		return
	}

	log.Printf(`%s: fail with status code %d: %s`, logp, resp.StatusCode, body)
}

// pushNotifSMTP send notification through SMTP.
func (wrk *worker) pushNotifSMTP(notifConfig *NotifConfig, scanReport *ScanReport) {
	var logp = `pushNotifSMTP`
	var msg = email.Message{}
	var err error

	err = msg.SetFrom(notifConfig.User)
	if err != nil {
		log.Printf(`%s: %s`, logp, err)
		return
	}

	for _, recipient := range notifConfig.Recipient {
		err = msg.AddTo(recipient)
		if err != nil {
			log.Printf(`%s: %s`, logp, err)
			return
		}
	}

	var subject string
	var text bytes.Buffer
	if scanReport.Success {
		subject = fmt.Sprintf(`[lilin] Service %s is up!`, scanReport.ID)
		err = notifConfig.upTmpl.Execute(&text, scanReport)
		if err != nil {
			log.Printf(`%s: %s`, logp, err)
			return
		}
	} else {
		subject = fmt.Sprintf(`[lilin] Service %s is down!`, scanReport.ID)
		err = notifConfig.downTmpl.Execute(&text, scanReport)
		if err != nil {
			log.Printf(`%s: %s`, logp, err)
			return
		}
	}

	msg.SetSubject(subject)

	err = msg.SetBodyText(text.Bytes())
	if err != nil {
		log.Printf(`%s: %s`, logp, err)
		return
	}

	var data []byte
	data, err = msg.Pack()
	if err != nil {
		log.Printf(`%s: %s`, logp, err)
		return
	}

	var mailtx = smtp.NewMailTx(notifConfig.User, notifConfig.Recipient, data)

	var clientOpts = smtp.ClientOptions{
		ServerURL:     notifConfig.RemoteURL,
		AuthUser:      notifConfig.User,
		AuthPass:      notifConfig.Password,
		AuthMechanism: smtp.SaslMechanismPlain,
	}
	var smtpc *smtp.Client
	smtpc, err = smtp.NewClient(clientOpts)
	if err != nil {
		log.Printf(`%s: %s`, logp, err)
		return
	}

	_, err = smtpc.MailTx(mailtx)
	if err != nil {
		log.Printf(`%s: %s`, logp, err)
	}

	_, err = smtpc.Quit()
	if err != nil {
		log.Printf(`%s: %s`, logp, err)
	}
}
