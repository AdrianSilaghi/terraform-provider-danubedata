package client

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// DatabaseReplica represents a read replica of a database instance.
type DatabaseReplica struct {
	Name                 string  `json:"name"`
	NodeID               string  `json:"node_id"`
	ReplicaIndex         int     `json:"replica_index"`
	Endpoint             *string `json:"endpoint"`
	Status               string  `json:"status"`
	Ready                bool    `json:"ready"`
	ReplicationStatus    *string `json:"replication_status"`
	SecondsBehindMaster  *int    `json:"seconds_behind_master"`
	IsReplicationHealthy bool    `json:"is_replication_healthy"`
	ReplicationRole      *string `json:"replication_role"`
}

// Live reports whether the row stands for a server the database still has. The
// listing keeps the rows of removed servers, terminated.
func (r DatabaseReplica) Live() bool { return !strings.EqualFold(r.Status, "terminated") }

// DatabaseReplicaMaster represents the master node in a replica listing.
type DatabaseReplicaMaster struct {
	Name     string  `json:"name"`
	NodeID   string  `json:"node_id"`
	Endpoint *string `json:"endpoint"`
	Status   string  `json:"status"`
	Ready    bool    `json:"ready"`
}

// DatabaseReplicaList is the response from listing replicas for an instance.
type DatabaseReplicaList struct {
	Replicas []DatabaseReplica     `json:"replicas"`
	Master   DatabaseReplicaMaster `json:"master"`
	Billing  struct {
		HourlyCostCents  int `json:"hourly_cost_cents"`
		MonthlyCostCents int `json:"monthly_cost_cents"`
	} `json:"billing"`
}

// Replica returns the live replica with the node id, or nil.
func (l *DatabaseReplicaList) Replica(nodeID string) *DatabaseReplica {
	for i := range l.Replicas {
		if l.Replicas[i].NodeID == nodeID && l.Replicas[i].Live() {
			return &l.Replicas[i]
		}
	}
	return nil
}

// LiveCount is the number of replicas the listing shows as present.
func (l *DatabaseReplicaList) LiveCount() int {
	count := 0
	for _, replica := range l.Replicas {
		if replica.Live() {
			count++
		}
	}
	return count
}

// AddDatabaseReplicasRequest is the payload for adding replicas.
type AddDatabaseReplicasRequest struct {
	ReplicaCount int `json:"replica_count"`
}

// ListDatabaseReplicas returns the master + replicas for a database instance.
func (c *Client) ListDatabaseReplicas(ctx context.Context, instanceID string) (*DatabaseReplicaList, error) {
	var resp DatabaseReplicaList
	if err := c.doRequest(ctx, "GET", fmt.Sprintf("/database/%s/replicas", instanceID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AddDatabaseReplicas asks for more replicas. The answer describes the scaling
// operation, not the new replicas: see WaitForNewDatabaseReplica.
func (c *Client) AddDatabaseReplicas(ctx context.Context, instanceID string, req AddDatabaseReplicasRequest) error {
	return c.doRequest(ctx, "POST", fmt.Sprintf("/database/%s/replicas", instanceID), req, nil)
}

// DeleteDatabaseReplica removes the replica at the given index.
func (c *Client) DeleteDatabaseReplica(ctx context.Context, instanceID string, replicaIndex int) error {
	return c.doRequest(ctx, "DELETE", fmt.Sprintf("/database/%s/replicas/%d", instanceID, replicaIndex), nil, nil)
}

// FindDatabaseReplica returns the live replica at the given index (or NotFoundError).
// An index can move to another server: use it only where no node id is known.
func (c *Client) FindDatabaseReplica(ctx context.Context, instanceID string, replicaIndex int) (*DatabaseReplica, error) {
	list, err := c.ListDatabaseReplicas(ctx, instanceID)
	if err != nil {
		return nil, err
	}
	for i := range list.Replicas {
		if list.Replicas[i].ReplicaIndex == replicaIndex && list.Replicas[i].Live() {
			return &list.Replicas[i], nil
		}
	}
	return nil, &NotFoundError{Resource: "database replica", ID: fmt.Sprintf("%s:%d", instanceID, replicaIndex)}
}

// FindDatabaseReplicaByNodeID returns the live replica with the node id (or NotFoundError).
func (c *Client) FindDatabaseReplicaByNodeID(ctx context.Context, instanceID, nodeID string) (*DatabaseReplica, error) {
	list, err := c.ListDatabaseReplicas(ctx, instanceID)
	if err != nil {
		return nil, err
	}
	if replica := list.Replica(nodeID); replica != nil {
		return replica, nil
	}
	return nil, &NotFoundError{Resource: "database replica", ID: nodeID}
}

// WaitForNewDatabaseReplica waits for a live replica that the listing taken
// before the add did not have.
func (c *Client) WaitForNewDatabaseReplica(ctx context.Context, instanceID string, before *DatabaseReplicaList, timeout time.Duration) (*DatabaseReplica, error) {
	var added *DatabaseReplica
	err := c.pollDatabaseReplicas(ctx, instanceID, timeout, func(list *DatabaseReplicaList) (bool, error) {
		for i := range list.Replicas {
			replica := &list.Replicas[i]
			// A former primary shows up as a replica, and a MySQL group member is not a read replica.
			if !replica.Live() || before.Replica(replica.NodeID) != nil || replica.NodeID == before.Master.NodeID ||
				(replica.ReplicationRole != nil && *replica.ReplicationRole == "group_secondary") {
				continue
			}
			if added == nil || replica.ReplicaIndex > added.ReplicaIndex {
				added = replica
			}
		}
		return added != nil, nil
	})
	return added, err
}

// WaitForDatabaseReplicaReady waits for a replica to become ready.
func (c *Client) WaitForDatabaseReplicaReady(ctx context.Context, instanceID, nodeID string, timeout time.Duration) error {
	return c.pollDatabaseReplicas(ctx, instanceID, timeout, func(list *DatabaseReplicaList) (bool, error) {
		replica := list.Replica(nodeID)
		if replica == nil {
			return false, nil
		}
		if replica.Ready {
			return true, nil
		}
		if strings.EqualFold(replica.Status, "error") || strings.EqualFold(replica.Status, "failed") {
			return false, fmt.Errorf("database replica %s entered error state", nodeID)
		}
		return false, nil
	})
}

// WaitForDatabaseReplicaRemoved waits until the node is gone, or the database has
// fewer replicas than liveBefore: the API may remove another server than the
// one named, and the node may have been promoted to primary.
func (c *Client) WaitForDatabaseReplicaRemoved(ctx context.Context, instanceID, nodeID string, liveBefore int, timeout time.Duration) error {
	return c.pollDatabaseReplicas(ctx, instanceID, timeout, func(list *DatabaseReplicaList) (bool, error) {
		gone := list.Replica(nodeID) == nil && list.Master.NodeID != nodeID
		return gone || list.LiveCount() < liveBefore || list.LiveCount() == 0, nil
	})
}

// pollDatabaseReplicas lists the replicas now and every 10 seconds until done.
func (c *Client) pollDatabaseReplicas(ctx context.Context, instanceID string, timeout time.Duration, done func(*DatabaseReplicaList) (bool, error)) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	tick := time.After(0)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick:
			tick = ticker.C
			list, err := c.ListDatabaseReplicas(ctx, instanceID)
			if err != nil {
				if IsNotFound(err) {
					continue
				}
				return fmt.Errorf("error checking database replica status: %w", err)
			}
			if ok, err := done(list); ok || err != nil {
				return err
			}
		}
	}
}
