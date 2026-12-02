// Package consts holds cross-cutting names shared by producers and consumers.
package consts

// Asynq queue names. They must exist in asynq.queues for the worker.
const (
	QueueCritical = "critical"
	QueueDefault  = "default"
	QueueLow      = "low"
)
