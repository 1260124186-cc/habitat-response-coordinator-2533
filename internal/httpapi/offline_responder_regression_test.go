package httpapi

import (
 "example.com/habitat-response-coordinator/internal/clock"
 "example.com/habitat-response-coordinator/internal/config"
 "example.com/habitat-response-coordinator/internal/model"
 "example.com/habitat-response-coordinator/internal/service"
 "example.com/habitat-response-coordinator/internal/store"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)
func TestOfflineResponderCannotBeAssigned(t *testing.T) {
 repo:=store.NewMemoryRepository(); c:=service.NewCoordinator(repo,clock.Fixed{Value:time.Date(2026,8,23,17,0,0,0,time.UTC)}); h:=NewServer(config.New(":0"),c)
 r,err:=repo.GetResponder("r-001");if err!=nil{t.Fatal(err)};r.Status=model.ResponderOffline;if err:=repo.UpdateResponder(r);err!=nil{t.Fatal(err)}
 create:=httptest.NewRequest(http.MethodPost,"/v1/incidents",strings.NewReader(`{"id":"offline-route","species":"owl","location":"grove","severity":"high","summary":"wing injury"}`));cw:=httptest.NewRecorder();h.ServeHTTP(cw,create);if cw.Code!=http.StatusCreated{t.Fatalf("create=%d",cw.Code)}
 req:=httptest.NewRequest(http.MethodPost,"/v1/incidents/offline-route/assign",strings.NewReader(`{"responder_id":"r-001"}`));w:=httptest.NewRecorder();h.ServeHTTP(w,req)
 if w.Code!=http.StatusConflict{t.Fatalf("assign=%d body=%s",w.Code,w.Body.String())}
 item,err:=repo.GetIncident("offline-route");if err!=nil{t.Fatal(err)};if item.Status!=model.StatusNew{t.Fatalf("incident=%s",item.Status)}
 after,err:=repo.GetResponder("r-001");if err!=nil{t.Fatal(err)};if after.Status!=model.ResponderOffline{t.Fatalf("responder=%s",after.Status)}
}
func TestAvailableResponderStillCanBeAssigned(t *testing.T) { repo:=store.NewMemoryRepository();c:=service.NewCoordinator(repo,clock.Fixed{});if _,err:=c.RegisterIncident(model.Incident{ID:"available-route",Species:"owl",Location:"grove",Severity:model.SeverityLow,Summary:"check"});err!=nil{t.Fatal(err)};if _,_,err:=c.AssignIncident("available-route","r-001");err!=nil{t.Fatal(err)} }
