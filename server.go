// SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-only

package lilin

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"sync"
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

	fs fs.ReadFileFS

	// updateq channel to receive notification when the new report coming
	// from worker.
	updateq chan struct{}

	Options ServerOptions

	pageIndexTmpl *template.Template
	pageIndexBody bytes.Buffer

	// pageIndexMutex guard the pageIndexBody between changes from worker
	// Reports (write) and when rendered to client (read).
	pageIndexMutex sync.Mutex
}

// NewServer create new server to serve the content of _www and HTTP APIs.
func NewServer(opts ServerOptions) (srv *Server, err error) {
	var logp = `NewServer`

	srv = &Server{
		Options: opts,
		updateq: make(chan struct{}, 1),
	}

	err = srv.Options.init()
	if err != nil {
		return nil, fmt.Errorf(`%s: %w`, logp, err)
	}

	srv.worker, err = newWorker(srv.Options.configDir)
	if err != nil {
		return nil, fmt.Errorf(`%s: %w`, logp, err)
	}

	err = srv.initFS()
	if err != nil {
	}

	err = srv.initTemplate()
	if err != nil {
		return nil, fmt.Errorf(`%s: %w`, logp, err)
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

func (srv *Server) initFS() (err error) {
	if srv.Options.IsDevelopment {
		var dirfs = os.DirFS(`_www`)
		if err != nil {
			return err
		}
		srv.fs = dirfs.(fs.ReadFileFS)
	} else {
		var subfs fs.FS
		subfs, err = fs.Sub(wwwFS, `_www`)
		if err != nil {
			return err
		}
		srv.fs = subfs.(fs.ReadFileFS)
	}
	return nil
}

func (srv *Server) initTemplate() (err error) {
	var logp = `initTemplate`

	srv.pageIndexTmpl = template.New("index.html").Funcs(template.FuncMap{
		`reverse`: func(rev []ScanReport) (ver []ScanReport) {
			var size = len(rev)
			ver = make([]ScanReport, size)
			for x := 0; x < len(rev); x++ {
				ver[size-x-1] = rev[x]
			}
			return ver
		},
		`statusString`: func(success bool) string {
			if success {
				return "UP"
			}
			return "DOWN"
		},
	})

	var tmplraw []byte
	tmplraw, err = srv.fs.ReadFile(`index.tmpl`)
	if err != nil {
		return fmt.Errorf(`%s: %w`, logp, err)
	}
	srv.pageIndexTmpl, err = srv.pageIndexTmpl.Parse(string(tmplraw))
	if err != nil {
		return fmt.Errorf(`%s: %w`, logp, err)
	}
	err = srv.pageIndexTmpl.Execute(&srv.pageIndexBody, &srv.worker.Reports)
	if err != nil {
		return fmt.Errorf(`%s: %w`, logp, err)
	}
	return nil
}

// ListenAndServe start handling request on incoming connections.
func (srv *Server) ListenAndServe() (err error) {
	go srv.update()
	go srv.worker.start(srv.updateq)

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
	srv.worker.stop()
	close(srv.updateq)
	return nil
}

func (srv *Server) ServeHTTP(resw http.ResponseWriter, req *http.Request) {
	var err error

	switch req.URL.Path {
	case `/`, `/index.html`:
		srv.pageIndexMutex.Lock()
		_, err = resw.Write(srv.pageIndexBody.Bytes())
		srv.pageIndexMutex.Unlock()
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

// update the index page body periodically only when there is changes from
// upstream worker.
// Since services may have different scanned interval (and may longer than
// default interval), it will takes times to update the index page body every
// times we receive updates from worker.
// Hence why we need to update only when changes happened.
func (srv *Server) update() {
	var ticker = time.NewTicker(defInterval)
	var c int
	var err error
	for {
		select {
		case _, ok := <-srv.updateq:
			if !ok {
				return
			}
			c++
		case <-ticker.C:
			if c == 0 {
				continue
			}
			c = 0

			srv.pageIndexMutex.Lock()
			srv.worker.Reports.Lock()

			srv.pageIndexBody.Reset()
			if srv.Options.IsDevelopment {
				err = srv.initTemplate()
			} else {
				err = srv.pageIndexTmpl.Execute(
					&srv.pageIndexBody,
					&srv.worker.Reports)
			}
			if err != nil {
				log.Printf(`update: pageIndexTmpl: %s`, err)
			}

			srv.worker.Reports.Unlock()
			srv.pageIndexMutex.Unlock()
		}
	}
}
