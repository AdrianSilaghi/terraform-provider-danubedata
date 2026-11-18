package resources

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
)

// An instance can only be stopped after its own DELETE endpoint has checked
// project ownership and delete permission and refused its running state.
func deleteInstance(ctx context.Context, id, label string,
	remove func(context.Context, string) error,
	status func(context.Context, string) (string, error),
	stop func(context.Context, string) error,
	wait func(context.Context, string, string, time.Duration) error,
	timeout time.Duration,
) error {
	waitedForProvisioning := false
	for {
		err := remove(ctx, id)
		var apiErr *client.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnprocessableEntity || apiErr.Message != label+" cannot be destroyed in its current state" {
			return err
		}

		switch apiErr.ResourceStatus {
		case "running":
			if stop == nil {
				return err
			}
			if err := stop(ctx, id); err != nil {
				return fmt.Errorf("stopping %s before deletion: %w", label, err)
			}
			if err := wait(ctx, id, "stopped", timeout); err != nil {
				return err
			}
			return remove(ctx, id)
		case "destroying":
			return nil // The caller waits for removal.
		case "pending", "provisioning", "restoring":
			if waitedForProvisioning {
				return err
			}
			waitedForProvisioning = true
			if err := wait(ctx, id, "running", timeout); err != nil {
				current, readErr := status(ctx, id)
				if readErr != nil {
					return readErr
				}
				if current != "error" && current != "stopped" {
					return err
				}
			}
			// Recheck authority and the current precondition after provisioning.
			if ctx.Err() != nil {
				return ctx.Err()
			}
		default:
			return err
		}
	}
}
