// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"
)

const (
	pathAPIServicesSummary = `/lilin/api/services/summary`
)

const responseTemplateJSON = `{"code":%d,"name":%q,"message":%q}`

// Server define the HTTP server for APIs and serving web user interface.
type Server struct {
	httpd  *http.Server
	worker *worker

	Options ServerOptions
	Reports Reports

	pageIndexTmpl *template.Template
	pageIndexBody bytes.Buffer
}

// NewServer create new server to serve the content of _www and HTTP APIs.
func NewServer(opts ServerOptions) (srv *Server, err error) {
	var logp = `NewServer`

	srv = &Server{
		Options: opts,
		Reports: Reports{
			Services: map[string]ServiceReport{},
		},
	}

	err = srv.Options.init()
	if err != nil {
		return nil, fmt.Errorf(`%s: %w`, logp, err)
	}

	srv.worker, err = newWorker(srv.Options.configDir)
	if err != nil {
		return nil, fmt.Errorf(`%s: %w`, logp, err)
	}

	for name := range srv.worker.Services {
		srv.Reports.Services[name] = ServiceReport{
			Name: name,
		}
	}

	srv.pageIndexTmpl, err = template.ParseFS(wwwFS, `_www/index.tmpl`)
	if err != nil {
		return nil, err
	}
	err = srv.pageIndexTmpl.Execute(&srv.pageIndexBody, &srv.Reports)
	if err != nil {
		return nil, err
	}

	var mux = http.NewServeMux()
	mux.Handle(`GET /`, srv)

	srv.httpd = &http.Server{
		Addr:         srv.Options.Address,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
	return srv, nil
}

// ListenAndServe start handling request on incoming connections.
func (srv *Server) ListenAndServe() (err error) {
	log.Printf(`lilin: starting HTTP server at %s`, srv.Options.Address)

	err = srv.httpd.ListenAndServe()
	if err != nil {
		return fmt.Errorf(`ListenAndServe: %w`, err)
	}
	return nil
}

// Shutdown gracefully shuts down the server without interrupting any active
// connections, similar to [http.Server.Shutdown]
func (srv *Server) Shutdown(ctx context.Context) (err error) {
	err = srv.httpd.Shutdown(ctx)
	if err != nil {
		return fmt.Errorf(`Shutdown: %w`, err)
	}
	return nil
}

func (srv *Server) ServeHTTP(resw http.ResponseWriter, req *http.Request) {
	var err error

	switch req.URL.Path {
	case `/`, `/index.html`:
		_, err = resw.Write(srv.pageIndexBody.Bytes())
		if err != nil {
			srv.internalError(resw, err)
		}
		return
	}

	http.Redirect(resw, req, `/`, http.StatusSeeOther)
}

func (srv *Server) internalError(resw http.ResponseWriter, err error) {
	resw.WriteHeader(http.StatusInternalServerError)
	_, err = resw.Write([]byte(err.Error()))
	if err != nil {
		log.Println(`internalError:`, err.Error())
	}
}
