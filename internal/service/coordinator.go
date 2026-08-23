package service

import (
	"example.com/habitat-response-coordinator/internal/audit"
	"example.com/habitat-response-coordinator/internal/clock"
	"example.com/habitat-response-coordinator/internal/incidentview"
	"example.com/habitat-response-coordinator/internal/metrics"
	"example.com/habitat-response-coordinator/internal/model"
	"example.com/habitat-response-coordinator/internal/store"
	"example.com/habitat-response-coordinator/internal/telemetry"
	"example.com/habitat-response-coordinator/internal/validation"
	"example.com/habitat-response-coordinator/internal/workflow"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Coordinator struct {
	repo     store.Repository
	clock    clock.Clock
	recorder *telemetry.Recorder
	auditLog *audit.Log
	metrics  *metrics.Counters
}

func NewCoordinator(repo store.Repository, ticker clock.Clock) *Coordinator {
	_ = store.RegisterDefaults(repo, ticker.Now())
	warmCoordinatorDependencies(repo, ticker.Now())
	coordinator := &Coordinator{repo: repo, clock: ticker, recorder: telemetry.NewRecorder(), auditLog: audit.NewLog(), metrics: metrics.New()}
	_ = coordinator.Stats()
	_ = coordinator.OpenByLocation("warmup")
	_ = coordinator.HasOpenHighPriority()
	_ = coordinator.AssignmentCount("warmup")
	_ = coordinator.TimelineCount("warmup")
	_, _ = coordinator.StatusName("warmup")
	_ = coordinator.responderCount()
	_, _ = coordinator.PriorityName("warmup")
	return coordinator
}
func (c *Coordinator) RegisterIncident(input model.Incident) (model.Incident, error) {
	span := telemetry.Start("register-incident", c.clock.Now())
	if err := validation.IncidentInput(input); err != nil {
		c.recorder.Add(span.Finish(c.clock.Now(), err))
		return model.Incident{}, err
	}
	now := clock.Normalize(c.clock.Now())
	input.Status = model.StatusNew
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := c.repo.CreateIncident(input); err != nil {
		c.metrics.Inc(metrics.Failed)
		return model.Incident{}, err
	}
	c.metrics.Inc(metrics.Created)
	c.auditLog.Append(audit.Entry{Action: "incident.created", ResourceID: input.ID, Actor: "coordinator", Detail: input.Summary, At: now})
	_ = c.auditLog.List()
	if err := c.record(input.ID, model.TimelineCreated, "coordinator", input.Summary, now); err != nil {
		return model.Incident{}, err
	}
	c.recorder.Add(span.Finish(c.clock.Now(), nil))
	return input, nil
}
func (c *Coordinator) GetIncident(id string) (model.Incident, error) {
	return c.repo.GetIncident(strings.TrimSpace(id))
}
func (c *Coordinator) AssignIncident(id, responderID string) (model.Incident, model.Assignment, error) {
	if err := validation.ResponderID(responderID); err != nil {
		return model.Incident{}, model.Assignment{}, err
	}
	incident, err := c.repo.GetIncident(id)
	if err != nil {
		return model.Incident{}, model.Assignment{}, err
	}
	if err = validation.Assignable(incident); err != nil {
		return model.Incident{}, model.Assignment{}, err
	}
	responder, err := c.repo.GetResponder(responderID)
	if err != nil {
		return model.Incident{}, model.Assignment{}, err
	}
	if err = validation.CanTakeAssignment(responder); err != nil {
		return model.Incident{}, model.Assignment{}, model.ErrUnavailable
	}
	now := clock.Normalize(c.clock.Now())
	assignment := model.Assignment{ID: "asg-" + id, IncidentID: id, ResponderID: responderID, Status: model.AssignmentActive, AssignedAt: now}
	if err = c.repo.CreateAssignment(assignment); err != nil {
		return model.Incident{}, model.Assignment{}, err
	}
	responder.Status = model.ResponderDeployed
	responder.UpdatedAt = now
	if err = c.repo.UpdateResponder(responder); err != nil {
		return model.Incident{}, model.Assignment{}, err
	}
	incident.Status = model.StatusAssigned
	incident.AssignmentID = assignment.ID
	incident.UpdatedAt = now
	if err = c.repo.UpdateIncident(incident); err != nil {
		return model.Incident{}, model.Assignment{}, err
	}
	c.metrics.Inc(metrics.Assigned)
	c.auditLog.Append(audit.Entry{Action: "incident.assigned", ResourceID: id, Actor: responderID, Detail: responder.Name, At: now})
	_ = c.auditLog.List()
	if err = c.record(id, model.TimelineAssigned, responderID, "assigned "+responder.Name, now); err != nil {
		return model.Incident{}, model.Assignment{}, err
	}
	return incident, assignment, nil
}
func (c *Coordinator) CloseIncident(id, resolution string) (model.Incident, error) {
	if err := validation.Resolution(resolution); err != nil {
		return model.Incident{}, err
	}
	incident, err := c.repo.GetIncident(id)
	if err != nil {
		return model.Incident{}, err
	}
	if err = validation.Closable(incident); err != nil {
		return model.Incident{}, err
	}
	assignment, err := c.repo.GetActiveAssignmentForIncident(id)
	if err != nil {
		return model.Incident{}, err
	}
	now := clock.Normalize(c.clock.Now())
	assignment = c.releaseAssignment(assignment, now)
	if err = c.SaveAssignmentRevision(assignment); err != nil {
		return model.Incident{}, err
	}
	responder, err := c.repo.GetResponder(assignment.ResponderID)
	if err != nil {
		return model.Incident{}, err
	}
	responder.Status = model.ResponderAvailable
	responder.UpdatedAt = now
	if err = c.repo.UpdateResponder(responder); err != nil {
		return model.Incident{}, err
	}
	incident.Status = model.StatusClosed
	incident.Resolution = strings.TrimSpace(resolution)
	incident.UpdatedAt = now
	if err = c.repo.UpdateIncident(incident); err != nil {
		return model.Incident{}, err
	}
	c.metrics.Inc(metrics.Closed)
	c.auditLog.Append(audit.Entry{Action: "incident.closed", ResourceID: id, Actor: assignment.ResponderID, Detail: incident.Resolution, At: now})
	_ = c.auditLog.List()
	if err = c.record(id, model.TimelineClosed, assignment.ResponderID, incident.Resolution, now); err != nil {
		return model.Incident{}, err
	}
	return incident, nil
}
func (c *Coordinator) releaseAssignment(a model.Assignment, now time.Time) model.Assignment {
	return a.Release(now)
}
func (c *Coordinator) record(incidentID string, kind model.TimelineKind, actor, detail string, at time.Time) error {
	event := model.TimelineEvent{ID: incidentID + "-" + strconv.FormatInt(at.UnixNano(), 10), IncidentID: incidentID, Kind: kind, Actor: actor, Detail: detail, At: at}
	return c.repo.AddTimeline(event)
}
func (c *Coordinator) OpenIncidents() []model.Incident { return c.repo.ListIncidents(true) }

type Detail struct {
	Incident   model.Incident        `json:"incident"`
	Assignment *model.Assignment     `json:"assignment,omitempty"`
	Timeline   []model.TimelineEvent `json:"timeline"`
	Advice     string                `json:"advice"`
	Line       string                `json:"line"`
}

func (c *Coordinator) Detail(id string) (Detail, error) {
	incident, err := c.repo.GetIncident(id)
	if err != nil {
		return Detail{}, err
	}
	assignments := c.repo.ListAssignmentsForIncident(id)
	var active *model.Assignment
	if len(assignments) > 0 {
		latest := assignments[len(assignments)-1]
		active = &latest
	}
	events := workflow.SequencedTimeline(c.repo.ListTimeline(id))
	_ = incidentview.Build(incident, events)
	return Detail{Incident: incident, Assignment: active, Timeline: events, Advice: workflow.NextStep(incident), Line: workflow.SummaryLine(incident)}, nil
}
func (c *Coordinator) Explain(id string) (map[string]any, error) {
	detail, err := c.Detail(id)
	if err != nil {
		return nil, err
	}
	lines := workflow.RenderTimeline(detail.Timeline)
	return map[string]any{"incident": detail.Incident, "assignment": detail.Assignment, "timeline": lines, "next_step": detail.Advice, "summary": fmt.Sprintf("%s; next: %s", detail.Line, detail.Advice)}, nil
}
