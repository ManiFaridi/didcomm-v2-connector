// SPDX-License-Identifier: Apache-2.0
package main

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eclipse-xfsc/didcomm-v2-connector/internal/config"
	"github.com/eclipse-xfsc/didcomm-v2-connector/mediator"
	"github.com/eclipse-xfsc/didcomm-v2-connector/mediator/database"
	"github.com/gin-gonic/gin"
)

type readConnectionDatabase struct {
	database.Adapter
	err      error
	lookedUp string
}

func (d *readConnectionDatabase) GetMediatee(did string) (*database.Mediatee, error) {
	d.lookedUp = did
	return nil, d.err
}

func TestGetConnectionMissingAndDatabaseFailure(t *testing.T) {
	previousLogger := config.Logger
	config.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	t.Cleanup(func() { config.Logger = previousLogger })
	for _, tc := range []struct {
		name   string
		err    error
		status int
	}{
		{"missing Cassandra record", nil, http.StatusNotFound},
		{"database failure", errors.New("database unavailable"), http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := &readConnectionDatabase{err: tc.err}
			// No resolver: missing or failed lookups must return before DID resolution.
			app := application{mediator: &mediator.Mediator{Database: db}}
			router := gin.New()
			router.GET("/admin/connections/:did", app.GetConnection)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/connections/did:peer:missing", nil))
			if response.Code != tc.status || db.lookedUp != "did:peer:missing" {
				t.Fatalf("status %d, lookup %q", response.Code, db.lookedUp)
			}
		})
	}
}
