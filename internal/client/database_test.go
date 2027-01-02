package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestClient_CreateDatabase(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Method = %v, want POST", r.Method)
		}
		if r.URL.Path != "/database" {
			t.Errorf("Path = %v, want /database", r.URL.Path)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("failed to read request body: %v", err)
		}
		for _, field := range []string{"memory_size_mb", "cpu_cores", "storage_size_gb"} {
			if strings.Contains(string(body), field) {
				t.Errorf("request body must not contain %s, got: %s", field, body)
			}
		}

		var req CreateDatabaseRequest
		if err := json.Unmarshal(body, &req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		if req.Name != "my-database" {
			t.Errorf("Name = %v, want my-database", req.Name)
		}
		if req.Provider != "mysql" {
			t.Errorf("Provider = %v, want mysql", req.Provider)
		}
		if req.ResourceProfile != "small" {
			t.Errorf("ResourceProfile = %v, want small", req.ResourceProfile)
		}

		endpoint := "my-database.mysql.cluster.local"
		port := 3306
		dbName := "mydb"
		username := "admin"
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(createDatabaseResponse{
			Message: "Database instance created",
			Instance: DatabaseInstance{
				ID:              "db-123",
				Name:            "my-database",
				Status:          "creating",
				ResourceProfile: "small",
				CPUCores:        2,
				MemorySizeMB:    2048,
				StorageSizeGB:   20,
				DatabaseName:    &dbName,
				Version:         "8.0",
				Engine:          DatabaseEngine{ID: 1, Name: "mysql"},
				Endpoint:        &endpoint,
				Port:            &port,
				Username:        &username,
			},
		})
	})
	defer server.Close()

	c := newTestClient(server)
	db, err := c.CreateDatabase(context.Background(), CreateDatabaseRequest{
		Name:            "my-database",
		Provider:        "mysql",
		DatabaseName:    "mydb",
		Version:         "8.0",
		Datacenter:      "fsn1",
		ResourceProfile: "small",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if db.ID != "db-123" {
		t.Errorf("ID = %v, want db-123", db.ID)
	}
	if db.Name != "my-database" {
		t.Errorf("Name = %v, want my-database", db.Name)
	}
	if db.ResourceProfile != "small" {
		t.Errorf("ResourceProfile = %v, want small", db.ResourceProfile)
	}
}

func TestClient_UpdateDatabase_ClearsOptionalSettings(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		for field, want := range map[string]string{
			"parameter_group_id":          "null",
			"configuration":               "{}",
			"automated_snapshots_enabled": "false",
		} {
			if string(body[field]) != want {
				t.Errorf("%s = %s, want %s", field, body[field], want)
			}
		}
		_ = json.NewEncoder(w).Encode(updateDatabaseResponse{})
	})
	defer server.Close()

	empty := map[string]string{}
	disabled := false
	if _, err := newTestClient(server).UpdateDatabase(context.Background(), "db-1", UpdateDatabaseRequest{
		ParameterGroupID: new(*int), Configuration: &empty, AutomatedSnapshotsEnabled: &disabled,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestClient_CreateDatabase_UsesNumericParameterGroupID(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if string(body["parameter_group_id"]) != "42" {
			t.Errorf("parameter_group_id = %s, want 42", body["parameter_group_id"])
		}
		_ = json.NewEncoder(w).Encode(createDatabaseResponse{})
	})
	defer server.Close()
	id := 42
	if _, err := newTestClient(server).CreateDatabase(context.Background(), CreateDatabaseRequest{ParameterGroupID: &id}); err != nil {
		t.Fatal(err)
	}
}

func TestClient_GetDatabase(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Method = %v, want GET", r.Method)
		}
		if r.URL.Path != "/database/db-123" {
			t.Errorf("Path = %v, want /database/db-123", r.URL.Path)
		}

		endpoint := "my-database.mysql.cluster.local"
		port := 3306
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(showDatabaseResponse{
			Instance: DatabaseInstance{
				ID:            "db-123",
				Name:          "my-database",
				Status:        "running",
				CPUCores:      2,
				MemorySizeMB:  2048,
				StorageSizeGB: 20,
				Version:       "8.0",
				Engine:        DatabaseEngine{ID: 1, Name: "mysql"},
				Provider:      Provider{ID: 1, Name: "MySQL", Type: "mysql"},
				Endpoint:      &endpoint,
				Port:          &port,
			},
			ConnectionInfo: "mysql://admin@my-database.mysql.cluster.local:3306/mydb",
			MonthlyCost:    29.99,
		})
	})
	defer server.Close()

	c := newTestClient(server)
	db, err := c.GetDatabase(context.Background(), "db-123")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if db.ID != "db-123" {
		t.Errorf("ID = %v, want db-123", db.ID)
	}
	if db.Status != "running" {
		t.Errorf("Status = %v, want running", db.Status)
	}
	if db.StorageSizeGB != 20 {
		t.Errorf("StorageSizeGB = %v, want 20", db.StorageSizeGB)
	}
	if db.Provider.Type != "mysql" {
		t.Errorf("Provider.Type = %v, want mysql", db.Provider.Type)
	}
}

func TestClient_GetDatabase_NotFound(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message": "Database instance not found"}`))
	})
	defer server.Close()

	c := newTestClient(server)
	_, err := c.GetDatabase(context.Background(), "nonexistent")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !IsNotFound(err) {
		t.Errorf("expected not found error, got %v", err)
	}
}

func TestClient_UpdateDatabase(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" {
			t.Errorf("Method = %v, want PUT", r.Method)
		}
		if r.URL.Path != "/database/db-123" {
			t.Errorf("Path = %v, want /database/db-123", r.URL.Path)
		}

		var req UpdateDatabaseRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		if req.ResourceProfile != "large" {
			t.Errorf("ResourceProfile = %v, want large", req.ResourceProfile)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(updateDatabaseResponse{
			Message: "Database instance updated",
			Instance: DatabaseInstance{
				ID:              "db-123",
				Name:            "my-database",
				ResourceProfile: "large",
				CPUCores:        4,
				MemorySizeMB:    4096,
				StorageSizeGB:   20,
				Engine:          DatabaseEngine{ID: 1, Name: "mysql"},
			},
		})
	})
	defer server.Close()

	c := newTestClient(server)
	db, err := c.UpdateDatabase(context.Background(), "db-123", UpdateDatabaseRequest{
		ResourceProfile: "large",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if db.ResourceProfile != "large" {
		t.Errorf("ResourceProfile = %v, want large", db.ResourceProfile)
	}
}

func TestClient_UpdateDatabase_StorageSizeGB(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		if got, ok := body["storage_size_gb"]; !ok || got != float64(50) {
			t.Errorf("storage_size_gb = %v (present=%v), want 50", got, ok)
		}
		for _, field := range []string{"memory_size_mb", "cpu_cores"} {
			if _, ok := body[field]; ok {
				t.Errorf("request body must not contain %s", field)
			}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(updateDatabaseResponse{
			Message: "Database instance updated",
			Instance: DatabaseInstance{
				ID:            "db-123",
				Name:          "my-database",
				StorageSizeGB: 50,
				Engine:        DatabaseEngine{ID: 1, Name: "mysql"},
			},
		})
	})
	defer server.Close()

	c := newTestClient(server)
	storageSizeGB := 50
	db, err := c.UpdateDatabase(context.Background(), "db-123", UpdateDatabaseRequest{
		StorageSizeGB: &storageSizeGB,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if db.StorageSizeGB != 50 {
		t.Errorf("StorageSizeGB = %v, want 50", db.StorageSizeGB)
	}
}

func TestClient_DeleteDatabase(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("Method = %v, want DELETE", r.Method)
		}
		if r.URL.Path != "/database/db-123" {
			t.Errorf("Path = %v, want /database/db-123", r.URL.Path)
		}
		if r.URL.RawQuery != "permanent=true" {
			t.Errorf("Query = %v, want permanent=true", r.URL.RawQuery)
		}

		w.WriteHeader(http.StatusNoContent)
	})
	defer server.Close()

	c := newTestClient(server)
	err := c.DeleteDatabase(context.Background(), "db-123")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_StartDatabase(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Method = %v, want POST", r.Method)
		}
		if r.URL.Path != "/database/db-123/start" {
			t.Errorf("Path = %v, want /database/db-123/start", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"message": "Database starting"}`))
	})
	defer server.Close()

	c := newTestClient(server)
	err := c.StartDatabase(context.Background(), "db-123")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_StopDatabase(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Method = %v, want POST", r.Method)
		}
		if r.URL.Path != "/database/db-123/stop" {
			t.Errorf("Path = %v, want /database/db-123/stop", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	c := newTestClient(server)
	err := c.StopDatabase(context.Background(), "db-123")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_GetDatabaseCredentials(t *testing.T) {
	server := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Method = %v, want GET", r.Method)
		}
		if r.URL.Path != "/database/db-123/credentials" {
			t.Errorf("Path = %v, want /database/db-123/credentials", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(DatabaseCredentials{
			ConnectionInfo: "mysql://admin@my-database.mysql.cluster.local:3306/mydb",
			Username:       "admin",
			Password:       "secret-password",
		})
	})
	defer server.Close()

	c := newTestClient(server)
	creds, err := c.GetDatabaseCredentials(context.Background(), "db-123")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if creds.Username != "admin" {
		t.Errorf("Username = %v, want admin", creds.Username)
	}
	if creds.Password != "secret-password" {
		t.Errorf("Password = %v, want secret-password", creds.Password)
	}
}
