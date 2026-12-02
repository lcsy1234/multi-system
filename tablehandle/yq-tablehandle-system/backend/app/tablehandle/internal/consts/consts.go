// Package consts holds cross-cutting names shared by producers and consumers.
package consts

// Asynq queue names. They must exist in asynq.queues for the worker.
const (
	QueueCritical = "critical"
	QueueDefault  = "default"
	QueueLow      = "low"
)

const (
	ReportJobPending      = "PENDING"
	ReportJobReading      = "READING"
	ReportJobReady        = "READY"
	ReportJobSourceFailed = "SOURCE_FAILED"
	ReportJobRunning      = "RUNNING"
	ReportJobDone         = "DONE"
	ReportJobPartial      = "PARTIAL"
	ReportJobFailed       = "FAILED"
	ReportItemReview      = "PENDING_REVIEW"
	ReportItemConfirmed   = "CONFIRMED"
	ReportItemFailed      = "FAILED"
)
