package exec

import (
	"context"
	"testing"
)

func TestJobMetadataIsDetachedAndGrantsNoPrivilege(t *testing.T) {
	ctx := context.Background()
	if _, ok := JobFromContext(ctx); ok {
		t.Fatal("ordinary request has a job")
	}
	original := JobContext{JobID: "run", UserID: "user", TenantID: "tenant"}
	ctx = WithJob(ctx, original)
	job, ok := JobFromContext(ctx)
	if !ok || job != original {
		t.Fatal("missing job")
	}
	job.UserID = "changed"
	if got, _ := JobFromContext(ctx); got != original || InvocationFromContext(ctx).MayBypassRowAuthorization() || IsCacheWarmup(ctx) {
		t.Fatal("job metadata changed authorization or identity")
	}
}
