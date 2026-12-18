package main
import ("net/http/httptest"; "strings"; "testing")
func TestHealth(t *testing.T) {
 rec:=httptest.NewRecorder(); handler().ServeHTTP(rec,httptest.NewRequest("GET","/api/health",nil))
 if !strings.Contains(rec.Body.String(),`"agente":"ara1656"`) { t.Fatalf("health %s",rec.Body.String()) }
 rec=httptest.NewRecorder(); handler().ServeHTTP(rec,httptest.NewRequest("GET","/",nil))
 if !strings.Contains(rec.Body.String(),"data-lang") { t.Fatal("page") }
}
