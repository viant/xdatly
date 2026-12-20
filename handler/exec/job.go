package exec

import "context"

// JobContext describes an executing job. Identifiers are opaque to the
// framework. This metadata alone never authenticates a principal.
type JobContext struct {
	JobID    string
	UserID   string
	TenantID string
}

type jobKey struct{}

// WithJob carries an immutable copy of job metadata to downstream handlers.
// It does not change the invocation's authorization policy.
func WithJob(ctx context.Context, job JobContext) context.Context {
	return context.WithValue(ctx, jobKey{}, job)
}

func JobFromContext(ctx context.Context) (JobContext, bool) {
	if ctx == nil {
		return JobContext{}, false
	}
	job, ok := ctx.Value(jobKey{}).(JobContext)
	return job, ok && job.JobID != ""
}
