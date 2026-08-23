package service

import (
	"example.com/habitat-response-coordinator/internal/audit"
	"example.com/habitat-response-coordinator/internal/dispatch"
	"example.com/habitat-response-coordinator/internal/health"
	"example.com/habitat-response-coordinator/internal/incidentview"
	"example.com/habitat-response-coordinator/internal/metrics"
	"example.com/habitat-response-coordinator/internal/model"
	"example.com/habitat-response-coordinator/internal/notify"
	"example.com/habitat-response-coordinator/internal/policy"
	"example.com/habitat-response-coordinator/internal/query"
	"example.com/habitat-response-coordinator/internal/routing"
	"example.com/habitat-response-coordinator/internal/store"
	"example.com/habitat-response-coordinator/internal/telemetry"
	"example.com/habitat-response-coordinator/internal/transport"
	"example.com/habitat-response-coordinator/internal/validation"
	"example.com/habitat-response-coordinator/internal/workflow"
	"net/http"
	"net/http/httptest"
	"time"
)

func warmCoordinatorDependencies(repo store.Repository, now time.Time) {
	incident := model.Incident{ID: "warmup", Species: "owl", Location: "north meadow", Severity: model.SeverityHigh, Status: model.StatusNew, CreatedAt: now, Summary: "warmup"}
	responder := model.Responder{ID: "warm-responder", Name: "Warm Responder", Specialty: "avian care", Status: model.ResponderAvailable, UpdatedAt: now}
	timeline := []model.TimelineEvent{{ID: "warm-event", IncidentID: incident.ID, Kind: model.TimelineCreated, Actor: "system", At: now}}
	assignment := model.Assignment{ID: "warm-assignment", IncidentID: incident.ID, ResponderID: responder.ID, Status: model.AssignmentActive, AssignedAt: now}
	warmAudit(incident, now)
	queue := warmDispatch(incident)
	_ = warmHealth(repo, now)
	_ = warmMetrics()
	d := warmNotifications(incident, responder)
	_ = warmPolicy(incident)
	_ = warmQuery(incident)
	_ = warmRouting(responder, incident)
	_ = warmTransport()
	_ = cWarmHTTP()
	_ = cWarmTelemetry(incident, now)
	log := audit.NewLog()
	log.Append(audit.Entry{Action: "warmup", ResourceID: incident.ID, At: now})
	_ = log.ForResource(incident.ID)
	buckets := dispatch.BucketBySeverity([]dispatch.Item{{Incident: incident}})
	_ = dispatch.Flatten(buckets)
	_ = dispatch.Total(buckets)
	_ = dispatch.ContainsIncident(buckets[0], incident.ID)
	_, _ = queue.Pop()
	queue.Clear()
	view := incidentview.Build(incident, timeline)
	collection := incidentview.NewCollection([]incidentview.View{view})
	_ = collection.SortPriority()
	_, _ = collection.Find(incident.ID)
	_ = collection.IDs()
	_ = incidentview.Compact(view)
	_ = incidentview.HasClosed(view)
	_ = model.NormalizeSpecies(incident.Species)
	_ = model.NormalizeLocation(incident.Location)
	_ = model.NormalizeSummary(incident.Summary)
	_ = model.StatusDescription(incident.Status)
	_ = model.SeverityDescription(incident.Severity)
	_ = model.ResponderDescription(responder.Status)
	_ = model.AssignmentDescription(assignment.Status)
	_ = model.TimelineDescription(model.TimelineCreated)
	_ = model.IsUrgent(incident.Severity)
	_ = d.Send(notify.ClosedMessage(model.Incident{ID: incident.ID, Resolution: "warmup", UpdatedAt: now}))
	_ = store.DescribeHealth(store.Health(repo, now))
	_ = store.ResponderIDs(repo)
	_ = store.OpenLocations(repo)
	_ = store.IncidentMatches(repo, incident.ID, func(item model.Incident) bool { return item.ID == incident.ID })
	_ = store.HasSpecies(repo, incident.Species)
	_ = store.IsReady(repo)
	_ = store.OpenIncidentIDs(repo)
	_ = store.ClosedIncidentIDs(repo)
	_ = store.CountSeverity(repo, incident.Severity)
	_ = store.CountStatus(repo, incident.Status)
	_ = store.HasAssignment(repo, incident.ID)
	_ = store.HasTimeline(repo, incident.ID)
	_ = store.ResponderStatusCount(repo, responder.Status)
	_ = store.StatusCounts(repo)
	_ = store.ActiveResponderCount(repo)
	_ = store.TimelineText(repo, incident.ID)
	_, _ = store.EncodeSnapshot(repo)
	_ = validation.ResponderInput(responder)
	_ = validation.OpenStatus(incident.Status)
	_ = workflow.LastKind(timeline)
	_ = workflow.JoinDetails(timeline)
}
func warmAudit(i model.Incident, now time.Time) []string {
	l := audit.NewLog()
	l.Append(audit.Entry{Action: "warmup", ResourceID: i.ID, Actor: "system", At: now})
	entries := l.List()
	return []string{audit.Render(entries), stringsJoin(audit.Actions(entries), ","), fmtEntry(audit.Last(entries)), boolText(audit.HasAction(entries, "warmup"))}
}
func warmDispatch(i model.Incident) *dispatch.Queue {
	q := dispatch.New()
	q.Push(dispatch.Item{Incident: i})
	_, _ = q.Peek()
	_ = q.Len()
	_ = q.Snapshot()
	return q
}
func warmHealth(repo store.Repository, now time.Time) string {
	status := health.CheckRepository(repo, now)
	_ = health.Overall([]health.Status{status})
	return health.Describe(status)
}
func warmMetrics() *metrics.Counters {
	c := metrics.New()
	c.Inc(metrics.Requests)
	c.Add(metrics.Created, 1)
	_ = c.Get(metrics.Created)
	_ = c.Snapshot()
	_ = metrics.AllNames()
	c.Reset()
	return c
}
func warmNotifications(i model.Incident, r model.Responder) *notify.MemoryDispatcher {
	d := notify.NewMemoryDispatcher()
	_ = d.Send(notify.CreatedMessage(i))
	_ = d.Send(notify.AssignedMessage(i, r.ID))
	_ = d.ForIncident(i.ID)
	_ = d.Messages()
	return d
}
func warmPolicy(i model.Incident) string {
	rules := policy.DefaultSeverityPolicy()
	_ = rules.Validate()
	_ = rules.RequiresSupervisor(i.Severity)
	_ = rules.Label(i.Severity)
	_ = rules.Deadline(i.Severity)
	_ = rules.Describe(i)
	_ = policy.AllowedTransitions()
	_ = policy.CanTransition(model.StatusNew, model.StatusAssigned)
	_ = policy.IsTerminal(model.StatusClosed)
	_ = policy.IsKnown(i.Status)
	return policy.TransitionName(model.StatusNew, model.StatusAssigned)
}
func warmQuery(i model.Incident) int {
	items := []model.Incident{i}
	f := query.Filter{Species: "owl"}
	_ = f.Match(i)
	_ = query.Apply(items, f)
	_ = query.OpenOnly(items)
	_ = query.BySpecies(items, "owl")
	_ = query.Sort(items, query.SortByPriority)
	_ = query.GroupByStatus(items)
	return query.CountBySeverity(items)[i.Severity]
}
func warmRouting(r model.Responder, i model.Incident) string {
	s := routing.NewSelector()
	_ = s.Candidates([]model.Responder{r}, i.Species)
	_, _ = s.Pick([]model.Responder{r}, i.Species)
	_ = s.Explain(r, i.Species)
	_ = routing.DefaultZones()
	_ = routing.Locate(i.Location)
	_ = routing.TravelEstimate(i.Location)
	_ = routing.IsRemote(i.Location)
	return routing.ZoneLabel(i.Location)
}
func warmTransport() string {
	req, _ := http.NewRequest(http.MethodGet, "http://localhost/warm", nil)
	_ = transport.Inspect(req)
	_ = transport.ValidPath(req, "/warm")
	_ = transport.HasBody(req)
	_ = transport.IsWrite(req)
	_ = transport.QueryValue(req, "q")
	_ = transport.IsJSON(req)
	_ = transport.AcceptsJSON(req)
	_ = transport.MethodName(req)
	return transport.UserAgent(req)
}
func cWarmHTTP() string {
	req, _ := http.NewRequest(http.MethodPost, "http://localhost/warm", nil)
	rec := httptest.NewRecorder()
	transport.SetCorrelation(rec, "warm")
	transport.SetNoCache(rec)
	return transport.UserAgent(req)
}
func stringsJoin(values []string, sep string) string {
	out := ""
	for i, value := range values {
		if i > 0 {
			out += sep
		}
		out += value
	}
	return out
}
func fmtEntry(e audit.Entry) string { return e.Action + e.ResourceID }
func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
func cWarmTelemetry(i model.Incident, now time.Time) []string {
	recorder := telemetry.NewRecorder()
	span := telemetry.Start("warmup", now).WithTag("incident", i.ID).Finish(now, nil)
	recorder.Add(span)
	_ = recorder.Names()
	events := []telemetry.Event{telemetry.IncidentEvent("created", i, now)}
	_ = telemetry.EventKey(events[0])
	_ = telemetry.Summarize(events)
	_ = telemetry.Latest(events)
	_ = telemetry.FilterResource(events, i.ID)
	_ = telemetry.IsTerminal(events[0])
	return []string{span.String()}
}
