// SPDX-License-Identifier: Apache-2.0
package protocol

import (
	"testing"
	"github.com/eclipse-xfsc/didcomm-v2-connector/mediator/database"
)

func TestCloudEventPropertiesEmptyConnection(t *testing.T) {
	connection := &database.Mediatee{RemoteDid: "did:peer:test", RoutingKey: "route"}
	got := cloudEventProperties(connection)
	if got["remoteDid"] != connection.RemoteDid || got["routingKey"] != connection.RoutingKey { t.Fatal("Missing native routing metadata") }
	if connection.Properties != nil { t.Fatal("Notification changed stored connection properties") }
}

func TestCloudEventPropertiesPreserveLabelsWithoutMutation(t *testing.T) {
	connection := &database.Mediatee{RemoteDid: "did:peer:test", RoutingKey: "route", Properties: map[string]string{"label":"Partner"}}
	got := cloudEventProperties(connection)
	if got["label"] != "Partner" { t.Fatal("Connection label was lost") }
	got["label"] = "Changed"
	if connection.Properties["label"] != "Partner" || len(connection.Properties) != 1 { t.Fatal("Notification mutated the native connection") }
}
