package client

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"
)

const testQueueID = "4581ecef-f34f-4979-8bd2-c68aa334768b"

func TestQueueWaitRequiresSuccessfulTerminalOperation(t *testing.T) {
	for _, tc := range []struct {
		operation string
		success   bool
	}{{`{"terminal":true,"state":"failed"}`, false}, {`{"terminal":false,"state":"running"}`, false}, {`{"terminal":true,"state":"succeeded"}`, true}} {
		s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{"instance":{"id":"%s","status":"running","provider":"kafka"},"status_details":{"operation":%s}}`, testQueueID, tc.operation)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		_, err := newTestClient(s).WaitQueue(ctx, testQueueID, "running")
		cancel()
		s.Close()
		if (err == nil) != tc.success {
			t.Errorf("%s: %v", tc.operation, err)
		}
	}
}

func TestDeleteQueueDoesNotStopRunningRabbitMQ(t *testing.T) {
	for _, code := range []int{http.StatusForbidden, http.StatusUnprocessableEntity} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			attempts := 0
			s := newTestServer(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method + " " + r.URL.Path {
				case "GET /queue/" + testQueueID:
					fmt.Fprintf(w, `{"instance":{"id":"%s","status":"running","provider":"rabbitmq"}}`, testQueueID)
				case "DELETE /queue/" + testQueueID:
					attempts++
					w.WriteHeader(code)
					fmt.Fprint(w, `{"error":"deletion refused"}`)
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			defer s.Close()
			err := newTestClient(s).DeleteQueue(context.Background(), testQueueID)
			if err == nil || attempts != 1 {
				t.Fatalf("expected one refused deletion; attempts=%d err=%v", attempts, err)
			}
		})
	}
}
