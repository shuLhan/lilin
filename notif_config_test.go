// SPDX-License-Identifier: GPL-3.0-only
// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>

package lilin

import (
	"testing"

	"git.sr.ht/~shulhan/pakakeh.go/lib/test"
)

func TestNotifConfig_init(t *testing.T) {
	listCase := []struct {
		expError string
		config   NotifConfig
	}{{
		config: NotifConfig{
			Kind: notifKindSMTP,
		},
		expError: `notifConfig.init: smtp: empty user`,
	}, {
		config: NotifConfig{
			Kind: notifKindSMTP,
			User: `john.doe@example.local`,
		},
		expError: `notifConfig.init: smtp: empty password`,
	}, {
		config: NotifConfig{
			Kind:     notifKindSMTP,
			User:     `john.doe@example.local`,
			Password: `dummy`,
		},
		expError: `notifConfig.init: smtp: empty recipient`,
	}, {
		config: NotifConfig{
			Kind:     notifKindSMTP,
			User:     `john.doe@example.local`,
			Password: `dummy`,
			Recipient: []string{
				`jane.doe@example.local`,
			},
		},
	}}
	cfg := &ServerConfig{}
	for _, tc := range listCase {
		err := tc.config.init(cfg)
		if err != nil {
			test.Assert(t, ``, tc.expError, err.Error())
			continue
		}
	}
}
