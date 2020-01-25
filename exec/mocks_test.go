package exec

import (
	"math/rand"
	"time"

	"github.com/georgewfraser/calvinist/meta"
)

type mockFrame struct {
	now   time.Time
	rand  *rand.Rand
	slots []interface{}
	types []meta.Type
}

func (frame mockFrame) Now() time.Time {
	return frame.now
}

func (frame mockFrame) Rand() *rand.Rand {
	return frame.rand
}

func (frame mockFrame) Get(i Slot) interface{} {
	return frame.slots[i]
}
func (frame mockFrame) Set(i Slot, v interface{}) {
	frame.slots[i] = v
}
func (frame mockFrame) IsNull(i Slot) bool {
	return frame.slots[i] == nil
}
func (frame mockFrame) SetNull(i Slot) {
	frame.slots[i] = nil
}
func (frame mockFrame) Type(i Slot) meta.Type {
	return frame.types[i]
}
