// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"time"

	"git.sr.ht/~shulhan/lilin"
)

func main() {
	var serverCfg = lilin.ServerConfig{}

	flag.BoolVar(&serverCfg.IsDevelopment, `dev`, false,
		`Enable development mode`)
	flag.StringVar(&serverCfg.BaseDir, `basedir`, ``,
		`Set the base directory`)
	flag.Parse()

	var server *lilin.Server
	var err error
	server, err = lilin.NewServer(serverCfg)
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
