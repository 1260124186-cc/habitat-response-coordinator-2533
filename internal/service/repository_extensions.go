package service

import (
	"example.com/habitat-response-coordinator/internal/model"
	"example.com/habitat-response-coordinator/internal/store"
)

type revisionWriter interface{ ReplaceAssignment(model.Assignment) error }

func (c *Coordinator) repoWithRevision() revisionWriter { return c.repo.(revisionWriter) }
func (c *Coordinator) SaveAssignmentRevision(v model.Assignment) error {
	return c.repoWithRevision().ReplaceAssignment(v)
}
func (c *Coordinator) responderCount() int { return len(c.repo.ListResponders()) }

var _ store.Repository = (*store.MemoryRepository)(nil)
