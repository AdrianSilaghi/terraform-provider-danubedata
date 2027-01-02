package resources

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// A deleted resource still answers 200 until it is erased. It stays in state: a
// create would fail on the name it still holds.
func warnDeletedAwaitingErasure(diags *diag.Diagnostics, label, command, name, id, deleteAfter string) {
	diags.AddWarning(
		label+" is deleted and waiting to be erased",
		fmt.Sprintf("%s %q (%s) was deleted and is erased on %s. Until then it can be restored in the console or with `danube %s restore %s`. "+
			"A destroy or a replacement by Terraform erases it at once.", label, name, id, deleteAfter, command, id),
	)
}
