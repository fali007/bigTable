package types

import (
	"time"
)

type Timestamp int64

func Now() Timestamp { return Timestamp(time.Now().UnixMicro()) }
