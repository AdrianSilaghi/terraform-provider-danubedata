package resources

import (
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// A deleted resource still answers 200 until it is erased. It stays in state: a
// create would fail on the name it still holds.
func warnDeletedAwaitingErasure(diags *diag.Diagnostics, label, command, name, id, deleteAfter string) {
	next := fmt.Sprintf("is erased on %s. Until then it can be restored in the console or with `danube %s restore %s`. "+
		"A destroy or a replacement by Terraform erases it at once.", deleteAfter, command, id)
	// Past the date the API refuses a restore, although the resource may still answer.
	if at, err := time.Parse(time.RFC3339, deleteAfter); err == nil && !at.After(time.Now()) {
		next = fmt.Sprintf("its erase date, %s, has passed: it is being erased and can no longer be restored.", deleteAfter)
	}
	diags.AddWarning(
		label+" is deleted and waiting to be erased",
		fmt.Sprintf("%s %q (%s) was deleted and %s", label, name, id, next),
	)
}
