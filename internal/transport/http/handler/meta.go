package handler

import (
	"fmt"
	"net/http"
	"os"

	"m-bulk-manager-go/pkg/version"
)

type Meta struct{}

func (Meta) Root(w http.ResponseWriter, _ *http.Request) {
	host, _ := os.Hostname()
	fmt.Fprintf(w, "Hi, i am %s microservice. VERSION=%s", host, version.Version)
}

func (Meta) Hostname(w http.ResponseWriter, _ *http.Request) {
	host, _ := os.Hostname()
	fmt.Fprint(w, host)
}

func (Meta) Version(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintf(w, "VERSION=%s", version.Version)
}

func (Meta) Health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (Meta) NotImplementedPhase2(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	_, _ = w.Write([]byte(`{"message":"not implemented in Go v1 (phase 2)","errors":{}}`))
}
