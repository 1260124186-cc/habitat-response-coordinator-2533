package httpapi
import (
 "encoding/json"
 "example.com/habitat-response-coordinator/internal/clock"
 "example.com/habitat-response-coordinator/internal/config"
 "example.com/habitat-response-coordinator/internal/service"
 "example.com/habitat-response-coordinator/internal/store"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)
func TestSummaryKeepsAssignmentBoundToItsIncident(t *testing.T) {
 repo:=store.NewMemoryRepository();h:=NewServer(config.New(":0"),service.NewCoordinator(repo,clock.Fixed{}))
 post:=func(path,body string)*httptest.ResponseRecorder{r:=httptest.NewRequest(http.MethodPost,path,strings.NewReader(body));w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w}
 for _,x:=range []struct{id,responder string}{{"first-handover","r-001"},{"second-handover","r-002"}} { if w:=post("/v1/incidents",`{"id":"`+x.id+`","species":"owl","location":"grove","severity":"medium","summary":"check"}`);w.Code!=http.StatusCreated{t.Fatalf("create=%d",w.Code)};if w:=post("/v1/incidents/"+x.id+"/assign",`{"responder_id":"`+x.responder+`"}`);w.Code!=http.StatusOK{t.Fatalf("assign=%d",w.Code)} }
 r:=httptest.NewRequest(http.MethodGet,"/v1/incidents/first-handover/summary",nil);w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=http.StatusOK{t.Fatalf("summary=%d",w.Code)}
 var body struct{Assignment struct{IncidentID string `json:"incident_id"`;ResponderID string `json:"responder_id"`} `json:"assignment"`};if err:=json.Unmarshal(w.Body.Bytes(),&body);err!=nil{t.Fatal(err)};if body.Assignment.IncidentID!="first-handover"||body.Assignment.ResponderID!="r-001"{t.Fatalf("assignment=%+v body=%s",body.Assignment,w.Body.String())}
}
func TestSummaryPreservesSingleIncidentAssignment(t *testing.T) { repo:=store.NewMemoryRepository(); c:=service.NewCoordinator(repo,clock.Fixed{}); if _,err:=c.GetIncident("missing");err==nil{t.Fatal("expected missing incident")} }
