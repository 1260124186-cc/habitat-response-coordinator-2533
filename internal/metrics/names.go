package metrics

const (
	Created  = "incidents_created"
	Assigned = "incidents_assigned"
	Closed   = "incidents_closed"
	Failed   = "operations_failed"
	Requests = "http_requests"
)

func AllNames() []string { return []string{Created, Assigned, Closed, Failed, Requests} }
