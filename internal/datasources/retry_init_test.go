package datasources_test

import (
	"time"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
)

func init() { client.RetryDelay = time.Millisecond }
