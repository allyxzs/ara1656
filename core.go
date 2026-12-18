package main
import ("errors"; "math")
func num(d map[string]any, k string, def float64) float64 { if v,ok:=d[k].(float64); ok { return v }; return def }
func round(v float64) float64 { return math.Round(v) }
func round2(v float64) float64 { return math.Round(v*100)/100 }
var demoInput = map[string]any{ "parent1": 1.0, "parent2": 1.0 }

func compute(d map[string]any) (map[string]any, error) {
 p1, p2 := int(num(d, "parent1", 1)), int(num(d, "parent2", 1))
 if p1 < 0 || p1 > 2 || p2 < 0 || p2 > 2 { return nil, errors.New("genotype code must be 0, 1 or 2") }
 alleles := func(g int) [2]int { return [2]int{g / 2, (g + 1) / 2} } // 0=AA(0,0) 1=Aa(0,1) 2=aa(1,1)
 names := []string{"AA", "Aa", "aa"}
 counts := map[string]int{"AA": 0, "Aa": 0, "aa": 0}
 for _, x := range alleles(p1) { for _, y := range alleles(p2) { counts[names[x+y]]++ } }
 pct := func(n string) float64 { return float64(counts[n]) * 25 }
 return map[string]any{"parent1": names[p1], "parent2": names[p2],
  "AA_percent": pct("AA"), "Aa_percent": pct("Aa"), "aa_percent": pct("aa"),
  "dominant_phenotype_percent": pct("AA") + pct("Aa"),
  "recessive_phenotype_percent": pct("aa"),
  "carrier_percent": pct("Aa")}, nil
}

