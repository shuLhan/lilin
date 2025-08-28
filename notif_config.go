// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"fmt"
	"html/template"
	"net/url"
)

const (
	notifKindMattermost = `mattermost`
)

type NotifConfig struct {
	webhookURL *url.URL
	downTmpl   *template.Template
	upTmpl     *template.Template

	Kind         string `ini:"notif::kind"`
	WebhookURL   string `ini:"notif::webhook_url"`
	Channel      string `ini:"notif::channel"`
	DownTemplate string `ini:"notif::down_template"`
	UpTemplate   string `ini:"notif::up_template"`
}

func (notifConfig *NotifConfig) init() (err error) {
	switch notifConfig.Kind {
	case notifKindMattermost:
		notifConfig.webhookURL, err = url.Parse(notifConfig.WebhookURL)
		if err != nil {
			return fmt.Errorf(`invalid WebhookURL %q: %s`,
				notifConfig.WebhookURL, err)
		}
	default:
		return fmt.Errorf(`unknown notif kind: %s`, notifConfig.Kind)
	}
	if notifConfig.DownTemplate != "" {
		notifConfig.downTmpl = template.New(`down`)
		notifConfig.downTmpl, err = notifConfig.downTmpl.Parse(notifConfig.DownTemplate)
		if err != nil {
			return fmt.Errorf(`failed to parse down_template: %s`, err)
		}
	}
	if notifConfig.UpTemplate != "" {
		notifConfig.upTmpl = template.New(`up`)
		notifConfig.upTmpl, err = notifConfig.upTmpl.Parse(notifConfig.UpTemplate)
		if err != nil {
			return fmt.Errorf(`failed to parse up_template: %s`, err)
		}
	}
	return nil
}
