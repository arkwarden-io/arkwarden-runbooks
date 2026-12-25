// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"strings"
	"testing"
)

// What the providers' documentation says a command needs, so that a restore
// does not fail or quietly come out different from the live resource.
func TestCommandsCarryWhatTheProviderDocsRequire(t *testing.T) {
	// io1 and io2 volumes cannot be created without --iops.
	if !strings.Contains(awsVolumeDescribe, "Iops,Throughput") {
		t.Error("the volume read does not show IOPS and throughput")
	}
	// Without --network a new instance lands on the default network.
	if !strings.Contains(gcRedisCreate, "--network <VPC_NETWORK>") {
		t.Error("the Memorystore restore does not name the network")
	}
	// An AWS waiter exits with 255 long before a large restore is done.
	if givesUp(awsRDSWaitInstance) == "" || givesUp(awsRDSDescribe) != "" {
		t.Error("only an AWS wait says what to do when it gives up")
	}
}
