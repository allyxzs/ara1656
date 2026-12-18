package main
import ("encoding/json"; "fmt"; "net/http")
func handler() http.Handler {
 mux := http.NewServeMux()
 mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Header().Set("Content-Type","text/html; charset=utf-8"); fmt.Fprint(w,pageHTML) })
 mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(map[string]any{"ok":true,"agente":"ara1656","porta":16560}) })
 mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) { out,_:=compute(demoInput); json.NewEncoder(w).Encode(out) })
 mux.HandleFunc("/api/cross", func(w http.ResponseWriter, r *http.Request) {
   var d map[string]any
   if err:=json.NewDecoder(r.Body).Decode(&d); err!=nil { http.Error(w,"bad json",400); return }
   out,err:=compute(d); if err!=nil { http.Error(w,err.Error(),400); return }
   json.NewEncoder(w).Encode(out) })
 return mux
}
func serve() { fmt.Println("ARA 1656 at http://127.0.0.1:16560"); http.ListenAndServe("127.0.0.1:16560",handler()) }
