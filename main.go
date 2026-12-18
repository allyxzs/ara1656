package main
import ("encoding/json"; "fmt"; "os"; "strings")
func main() {
 args:=[]string{}; raw:=os.Args[1:]
 for i:=0;i<len(raw);i++ { if raw[i]=="--lang" { i++; continue }; if strings.HasPrefix(raw[i],"--lang=") { continue }; args=append(args,raw[i]) }
 cmd:="demo"; if len(args)>0 { cmd=args[0] }
 switch cmd {
 case "demo": out,_:=compute(demoInput); b,_:=json.MarshalIndent(out,"","  "); fmt.Println(string(b))
 case "--version": fmt.Println("ara1656 1.0.0")
 case "serve": serve()
 case "grafico": if len(args)>1 { os.WriteFile(args[1],[]byte(chartSVG),0644) } else { fmt.Print(chartSVG) }
 case "cross":
   d:=demoInput
   if len(args)>1 { raw,_:=os.ReadFile(args[1]); json.Unmarshal(raw,&d) }
   out,err:=compute(d); if err!=nil { fmt.Fprintln(os.Stderr,err); os.Exit(1) }
   b,_:=json.MarshalIndent(out,"","  "); fmt.Println(string(b))
 default: fmt.Fprintln(os.Stderr,"usage: demo | cross [file.json] | grafico [out.svg] | serve | --version"); os.Exit(2)
 }
}
