// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"time"

	"git.sr.ht/~shulhan/lilin"
)

func main() {
	var serverOpts = lilin.ServerOptions{
		BaseDir:       `testdata`,
		IsDevelopment: true,
	}

	var server *lilin.Server
	var err error
	server, err = lilin.NewServer(serverOpts)
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		err = server.ListenAndServe()
		if err != nil {
			log.Fatal(err)
		}
	}()

	var sigq = make(chan os.Signal, 1)
	signal.Notify(sigq, os.Interrupt)
	<-sigq

	var ctx = context.Background()
	var timeout = 5 * time.Second
	var cancelf context.CancelFunc
	ctx, cancelf = context.WithTimeout(ctx, timeout)
	defer cancelf()
	_ = server.Shutdown(ctx)
}
