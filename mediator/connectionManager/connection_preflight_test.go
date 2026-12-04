// SPDX-License-Identifier: Apache-2.0
package connectionmanager

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/eclipse-xfsc/didcomm-v2-connector/mediator/database"
	"github.com/eclipse-xfsc/didcomm-v2-connector/pkg/constants"
)

type preflightDatabase struct {
	database.Adapter
	exists   bool
	err      error
	lookedUp string
}

func (d *preflightDatabase) IsMediated(did string) (bool, error) {
	d.lookedUp = did
	return d.exists, d.err
}

func TestConnectDoesNotCreateRemoteRelationshipAfterLocalConflict(t *testing.T) {
	for _, tc := range []struct {
		name          string
		exists        bool
		dbError, want error
	}{
		{"already connected", true, nil, ERROR_CONNECTION_ALREADY_EXISTS},
		{"database unavailable", false, errors.New("test database unavailable"), ERROR_INTERNAL},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(500) }))
			defer srv.Close()
			db := &preflightDatabase{exists: tc.exists, err: tc.dbError}
			got, err := NewConnectionManager(db).Connect(srv.URL, "did:peer:existing", "did:peer:local", "")
			if !errors.Is(err, tc.want) || got != "" {
				t.Fatalf("unexpected result %q, %v", got, err)
			}
			if calls.Load() != 0 {
				t.Fatal("rejected local connection still contacted remote mediator")
			}
			if db.lookedUp != "did:peer:existing" {
				t.Fatal("lookup used the wrong peer DID")
			}
		})
	}
}

func TestConnectNewPeerStillRequestsAndReturnsNativeRoutingDid(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body["from"] != "did:peer:local" || body["type"] != "https://didcomm.org/coordinate-mediation/3.0/mediate-request" {
			t.Error("native request changed")
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"type": constants.PIURI_COORDINATE_MEDIATION_RESPOSE_GRANT, "body": map[string]interface{}{"routing_did": []string{"did:peer:route"}}})
	}))
	defer srv.Close()
	db := &preflightDatabase{}
	got, err := NewConnectionManager(db).Connect(srv.URL, "did:peer:new", "did:peer:local", "")
	if err != nil || got != "did:peer:route" || calls.Load() != 1 {
		t.Fatalf("new connection failed: %q, %v, %d calls", got, err, calls.Load())
	}
}
