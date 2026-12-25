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
	// An overwrite with versioning off leaves only a soft-deleted snapshot.
	for _, c := range []string{azBlobList, azStateVersions} {
		if !strings.Contains(c, "--include dsv") {
			t.Error("a blob list does not show snapshots")
		}
	}
	// An ElastiCache restore that names no parameter group gets the default one.
	for _, c := range []string{awsCacheGroupRestore, awsCacheRestore} {
		if !strings.Contains(c, "--cache-parameter-group-name") {
			t.Error("an ElastiCache restore does not name the parameter group")
		}
	}
	// The rollback needs a revision that is no longer active.
	if !strings.Contains(azContainerRevisions, "--all") {
		t.Error("the revision list hides inactive revisions")
	}
}
