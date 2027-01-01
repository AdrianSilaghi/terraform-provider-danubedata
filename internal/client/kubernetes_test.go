package client

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestKubernetesPoolReadRequiresReleasedPoolDetails(t *testing.T) {
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"data":{"id":"%s","name":"my-cluster","node_count":3}}`, testQueueID)
	})
	defer s.Close()
	_, err := newTestClient(s).GetKubernetes(context.Background(), testQueueID)
	if err == nil {
		t.Fatal("aggregate count alone cannot represent an individual pool")
	}
}
func TestClusterCreateRefusesBeforePOSTOnOldAPI(t *testing.T) {
	s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("mutation against incompatible API: %s", r.Method)
		}
		fmt.Fprint(w, `{"data":[]}`)
	})
	defer s.Close()
	if _, err := newTestClient(s).CreateKubernetes(context.Background(), KubernetesCreate{}); err == nil {
		t.Fatal("old API was accepted")
	}
}
