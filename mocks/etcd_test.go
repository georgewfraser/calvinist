package mocks

import "testing"

func TestLaunchTwice(t *testing.T) {
	LaunchEmbeddedEtcd()
	LaunchEmbeddedEtcd()
}
