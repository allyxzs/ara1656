package main
import ("encoding/json"; "os"; "regexp"; "strings"; "testing")
func TestKnown(t *testing.T) { r,err:=compute(map[string]any{"parent1":1.0,"parent2":1.0}); if err!=nil{t.Fatal(err)}; if r["Aa_percent"]!=50.0||r["aa_percent"]!=25.0{t.Fatalf("got %v",r)} }
func TestDemo(t *testing.T) { if _,err:=compute(demoInput); err!=nil { t.Fatal(err) } }
func TestTrilingual(t *testing.T) {
 m:=regexp.MustCompile(`(?s)const I18N=(\{.*\});\nlet lang`).FindStringSubmatch(pageHTML)
 if m==nil { t.Fatal("no I18N") }
 var d map[string]map[string]string
 if err:=json.Unmarshal([]byte(m[1]),&d); err!=nil { t.Fatal(err) }
 for _,l:=range []string{"en","pt","es"} { if len(d[l])!=len(d["en"]) { t.Fatalf("keys %s",l) }
   if !strings.Contains(pageHTML,`data-lang="`+l+`"`) { t.Fatalf("selector %s",l) } }
 if !strings.Contains(pageHTML,"localStorage") { t.Fatal("localStorage") }
 en,_:=os.ReadFile("README.md")
 if !strings.Contains(string(en),"README.pt-BR.md")||!strings.Contains(string(en),"README.es.md") { t.Fatal("readme links") }
}
