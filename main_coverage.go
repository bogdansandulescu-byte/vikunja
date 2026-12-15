// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

//go:build coverage

// This file is only compiled into the coverage build (Dockerfile.coverage,
// `go build -cover -covermode=atomic -tags coverage`). It starts a small private
// HTTP server that hands out the coverage counts while the app runs, because a
// -cover binary only writes them on a clean exit, which never happens in a pod.
// It is meant to be reached through `bns port-forward`, never a public host.

package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"runtime/coverage"
	"time"
)

func init() {
	addr := os.Getenv("COVERAGE_ADDR")
	if addr == "" {
		addr = ":9090"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /reset", resetCoverage)
	mux.HandleFunc("GET /profile", serveCoverageProfile)

	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		fmt.Fprintf(os.Stderr, "coverage server listening on %s\n", addr)
		if err := srv.ListenAndServe(); err != nil {
			fmt.Fprintf(os.Stderr, "coverage server stopped: %v\n", err)
		}
	}()
}

// resetCoverage sets all counters to zero, so a run only counts what happens after it.
func resetCoverage(w http.ResponseWriter, _ *http.Request) {
	if err := coverage.ClearCounters(); err != nil {
		http.Error(w, "clear counters: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// serveCoverageProfile returns the current counts as a Go text coverage profile.
func serveCoverageProfile(w http.ResponseWriter, r *http.Request) {
	dir, err := os.MkdirTemp("", "vikunja-covdata-")
	if err != nil {
		http.Error(w, "temp dir: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer os.RemoveAll(dir)

	if err := coverage.WriteMetaDir(dir); err != nil {
		http.Error(w, "write meta: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := coverage.WriteCountersDir(dir); err != nil {
		http.Error(w, "write counters: "+err.Error(), http.StatusInternalServerError)
		return
	}

	out, err := os.CreateTemp("", "vikunja-profile-*.txt")
	if err != nil {
		http.Error(w, "temp file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	out.Close()
	defer os.Remove(out.Name())

	covdata := os.Getenv("COVDATA_BIN")
	if covdata == "" {
		covdata = "/usr/local/bin/covdata"
	}
	//nolint:gosec // coverage-only debug build; the binary path comes from the image.
	cmd := exec.CommandContext(r.Context(), covdata, "textfmt", "-i="+dir, "-o="+out.Name())
	if msg, err := cmd.CombinedOutput(); err != nil {
		http.Error(w, fmt.Sprintf("covdata textfmt: %v: %s", err, msg), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	http.ServeFile(w, r, out.Name())
}
