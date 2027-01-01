package client

import "time"

func init() { RetryDelay, pollInterval = time.Millisecond, time.Millisecond }
