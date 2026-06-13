package profiles

import "time"

type Profile struct {
	Type      Type
	Timestamp time.Time
	Data      []byte
}
