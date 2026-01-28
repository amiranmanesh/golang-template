package lifecycle

import "context"

type JobGroup interface {
	// Context مشترک برای همه jobs
	Context() context.Context

	// Go : یه job جدید رو تحت این گروه اجرا می‌کنه (با panic-recover و wg)
	Go(name string, fn func(ctx context.Context))

	// Wait : صبر می‌کنه تا همه job ها تموم بشن یا timeout/cancel بشه
	Wait(ctx context.Context) error

	// Cancel : کنسل کردن context ریشه
	Cancel()
}
