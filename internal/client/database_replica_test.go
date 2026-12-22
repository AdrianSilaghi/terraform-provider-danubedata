package client

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestClient_ListDatabaseReplicas(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Method = %v, want GET", r.Method)
		}
		if r.URL.Path != "/database/db-123/replicas" {
			t.Errorf("Path = %v, want /database/db-123/replicas", r.URL.Path)
		}

		endpoint := "db-123-reader.tenant-1.svc.cluster.local"
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(DatabaseReplicaList{
			Master: DatabaseReplicaMaster{
				Name:     "db-123",
				NodeID:   "node-0",
				Endpoint: &endpoint,
				Status:   "running",
				Ready:    true,
			},
			Replicas: []DatabaseReplica{
				{Name: "db-123-r1", NodeID: "node-r1", ReplicaIndex: 1, Status: "running", Ready: true, IsReplicationHealthy: true},
			},
		})
	})
	defer server.Close()

	c := newTestClient(server)
	list, err := c.ListDatabaseReplicas(context.Background(), "db-123")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list.Replicas) != 1 {
		t.Fatalf("got %d replicas, want 1", len(list.Replicas))
	}
	if list.Replicas[0].ReplicaIndex != 1 {
		t.Errorf("ReplicaIndex = %v, want 1", list.Replicas[0].ReplicaIndex)
	}
	if list.Master.Name != "db-123" {
		t.Errorf("Master.Name = %v, want db-123", list.Master.Name)
	}
}

func TestClient_AddDatabaseReplicas(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Method = %v, want POST", r.Method)
		}
		if r.URL.Path != "/database/db-123/replicas" {
			t.Errorf("Path = %v, want /database/db-123/replicas", r.URL.Path)
		}

		var req AddDatabaseReplicasRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		if req.ReplicaCount != 2 {
			t.Errorf("ReplicaCount = %v, want 2", req.ReplicaCount)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		// What the API sends: the scaling operation, not the replicas.
		_, _ = w.Write([]byte(`{"message":"2 replicas added successfully","replicas":{"operation_id":"op-1","from_count":0,"to_count":2}}`))
	})
	defer server.Close()

	c := newTestClient(server)
	if err := c.AddDatabaseReplicas(context.Background(), "db-123", AddDatabaseReplicasRequest{ReplicaCount: 2}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_WaitForNewDatabaseReplica(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"master":{"node_id":"old-primary-now-master"},"replicas":[
			{"node_id":"known","replica_index":1,"status":"Running"},
			{"node_id":"member","replica_index":9,"status":"Running","replication_role":"group_secondary"},
			{"node_id":"revived","replica_index":2,"status":"Pending"},
			{"node_id":"gone","replica_index":7,"status":"Terminated"}]}`))
	})
	defer server.Close()

	// "revived" had a terminated row before: MariaDB and MySQL reuse a removed server's name.
	before := &DatabaseReplicaList{
		Master:   DatabaseReplicaMaster{NodeID: "old-primary-now-master"},
		Replicas: []DatabaseReplica{{NodeID: "known", Status: "Running"}, {NodeID: "revived", Status: "Terminated"}},
	}
	got, err := newTestClient(server).WaitForNewDatabaseReplica(context.Background(), "db", before, time.Second)
	if err != nil || got.NodeID != "revived" {
		t.Fatalf("new replica = %+v, %v", got, err)
	}
}

func TestClient_DeleteDatabaseReplica(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("Method = %v, want DELETE", r.Method)
		}
		if r.URL.Path != "/database/db-123/replicas/2" {
			t.Errorf("Path = %v, want /database/db-123/replicas/2", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "deleted", "status": "deleting"})
	})
	defer server.Close()

	c := newTestClient(server)
	err := c.DeleteDatabaseReplica(context.Background(), "db-123", 2)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
