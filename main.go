package main

import (
	"encoding/json"
	"html/template"
	"log"
	"math"
	"net/http"
	"strconv"
)

var t63Ne = []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 14, 16, 18, 20, 25, 30, 35, 40, 50, 60, 80, 100}
var t63Kv = []float64{0.1, 0.15, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8}
var t63 = [][]float64{
	{8.00, 5.33, 4.00, 2.67, 2.00, 1.60, 1.33, 1.14, 1.00},
	{6.22, 4.33, 3.39, 2.45, 1.98, 1.60, 1.33, 1.14, 1.00},
	{4.06, 2.89, 2.31, 1.74, 1.45, 1.34, 1.22, 1.14, 1.00},
	{3.24, 2.35, 1.91, 1.47, 1.25, 1.21, 1.12, 1.06, 1.00},
	{2.84, 2.09, 1.72, 1.35, 1.16, 1.16, 1.08, 1.03, 1.00},
	{2.64, 1.96, 1.62, 1.28, 1.14, 1.13, 1.06, 1.01, 1.00},
	{2.49, 1.86, 1.54, 1.23, 1.12, 1.10, 1.04, 1.00, 1.00},
	{2.37, 1.78, 1.48, 1.19, 1.10, 1.08, 1.02, 1.00, 1.00},
	{2.27, 1.71, 1.43, 1.16, 1.09, 1.07, 1.01, 1.00, 1.00},
	{2.18, 1.65, 1.39, 1.13, 1.07, 1.05, 1.00, 1.00, 1.00},
	{2.04, 1.56, 1.32, 1.08, 1.05, 1.03, 1.00, 1.00, 1.00},
	{1.94, 1.49, 1.27, 1.05, 1.02, 1.00, 1.00, 1.00, 1.00},
	{1.85, 1.43, 1.23, 1.02, 1.00, 1.00, 1.00, 1.00, 1.00},
	{1.78, 1.39, 1.19, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00},
	{1.72, 1.35, 1.16, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00},
	{1.60, 1.27, 1.10, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00},
	{1.51, 1.21, 1.05, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00},
	{1.44, 1.16, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00},
	{1.40, 1.13, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00},
	{1.30, 1.07, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00},
	{1.25, 1.03, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00},
	{1.16, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00},
	{1.00, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00, 1.00},
}

var t64Ne = []float64{1, 2, 3, 4, 5, 7, 10, 17, 37, 50}
var t64Kv = []float64{0.1, 0.15, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7}
var t64 = [][]float64{
	{8.00, 5.33, 4.00, 2.67, 2.00, 1.60, 1.33, 1.14},
	{5.01, 3.44, 2.69, 1.90, 1.52, 1.24, 1.11, 1.00},
	{2.40, 2.17, 1.80, 1.42, 1.23, 1.14, 1.08, 1.00},
	{2.28, 1.73, 1.46, 1.19, 1.06, 1.04, 1.00, 0.97},
	{1.31, 1.12, 1.02, 1.00, 0.98, 0.96, 0.94, 0.93},
	{1.20, 1.00, 0.96, 0.95, 0.94, 0.93, 0.92, 0.91},
	{1.10, 0.97, 0.91, 0.90, 0.90, 0.90, 0.90, 0.90},
	{0.80, 0.80, 0.80, 0.85, 0.85, 0.85, 0.90, 0.90},
	{0.75, 0.75, 0.75, 0.75, 0.75, 0.80, 0.85, 0.85},
	{0.65, 0.65, 0.65, 0.70, 0.70, 0.75, 0.80, 0.80},
}

func lookupKr(neVals, kvVals []float64, table [][]float64, ne, kv float64) float64 {
	if ne < neVals[0] {
		ne = neVals[0]
	}
	if ne > neVals[len(neVals)-1] {
		ne = neVals[len(neVals)-1]
	}
	if kv < kvVals[0] {
		kv = kvVals[0]
	}
	if kv > kvVals[len(kvVals)-1] {
		kv = kvVals[len(kvVals)-1]
	}
	ri := len(neVals) - 2
	for i := 0; i < len(neVals)-1; i++ {
		if ne <= neVals[i+1] {
			ri = i
			break
		}
	}
	ci := len(kvVals) - 2
	for i := 0; i < len(kvVals)-1; i++ {
		if kv <= kvVals[i+1] {
			ci = i
			break
		}
	}
	r0, r1 := neVals[ri], neVals[ri+1]
	c0, c1 := kvVals[ci], kvVals[ci+1]
	tr := (ne - r0) / (r1 - r0)
	tc := (kv - c0) / (c1 - c0)
	v00 := table[ri][ci]
	v01 := table[ri][ci+1]
	v10 := table[ri+1][ci]
	v11 := table[ri+1][ci+1]
	return (v00*(1-tr)+v10*tr)*(1-tc) + (v01*(1-tr)+v11*tr)*tc
}

type EP struct {
	N     float64
	Pn    float64
	Kv    float64
	Tgphi float64
}

type CalcResult struct {
	KvGrSHR float64 `json:"kvGrSHR"`
	NeSHR   float64 `json:"neSHR"`
	KrSHR   float64 `json:"krSHR"`
	PpSHR   float64 `json:"ppSHR"`
	QpSHR   float64 `json:"qpSHR"`
	SpSHR   float64 `json:"spSHR"`
	IpSHR   float64 `json:"ipSHR"`
	KvGrW   float64 `json:"kvGrW"`
	NeW     float64 `json:"neW"`
	KrW     float64 `json:"krW"`
	PpW     float64 `json:"ppW"`
	QpW     float64 `json:"qpW"`
	SpW     float64 `json:"spW"`
	IpW     float64 `json:"ipW"`
}

func calcGroup(eps []EP, useT04 bool, un float64) (kvGr, ne, kr, pp, qp, sp, ip float64) {
	var sumNPn, sumNPnKv, sumNPnKvTg, sumNPn2 float64
	for _, e := range eps {
		nPn := e.N * e.Pn
		sumNPn += nPn
		sumNPnKv += nPn * e.Kv
		if e.Tgphi >= 0 {
			sumNPnKvTg += nPn * e.Kv * e.Tgphi
		}
		sumNPn2 += e.N * e.Pn * e.Pn
	}
	kvGr = sumNPnKv / sumNPn
	ne = math.Floor(sumNPn * sumNPn / sumNPn2)
	if ne < 1 {
		ne = 1
	}
	if useT04 {
		kr = r2(lookupKr(t64Ne, t64Kv, t64, ne, kvGr))
	} else {
		kr = r2(lookupKr(t63Ne, t63Kv, t63, ne, kvGr))
	}
	pp = kr * sumNPnKv
	qp = sumNPnKvTg
	if ne <= 10 {
		qp = 1.1 * sumNPnKvTg
	}
	sp = math.Sqrt(pp*pp + qp*qp)
	ip = pp / un
	kvGr = r2(kvGr)
	pp = r2(pp)
	qp = r2(qp)
	sp = r2(sp)
	ip = r2(ip)
	return
}

func r2(v float64) float64 { return math.Round(v*100) / 100 }

func pf(r *http.Request, key string, def float64) float64 {
	s := r.FormValue(key)
	if s == "" {
		return def
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return def
	}
	return v
}

func calcHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", 405)
		return
	}
	r.ParseForm()

	pn1 := pf(r, "pn1", 21)
	kv6 := pf(r, "kv6", 0.22)
	tg4 := pf(r, "tg4", 1.56)

	const un = 0.38

	shr1 := []EP{
		{N: 4, Pn: pn1, Kv: 0.15, Tgphi: 1.33},
		{N: 2, Pn: 14, Kv: 0.12, Tgphi: 1.0},
		{N: 4, Pn: 42, Kv: 0.15, Tgphi: 1.33},
		{N: 1, Pn: 36, Kv: 0.3, Tgphi: tg4},
		{N: 1, Pn: 20, Kv: 0.5, Tgphi: 0.75},
		{N: 1, Pn: 40, Kv: kv6, Tgphi: 1.0},
		{N: 2, Pn: 32, Kv: 0.21, Tgphi: 1.0},
		{N: 1, Pn: 20, Kv: 0.65, Tgphi: 0.75},
	}

	kvGrSHR, neSHR, krSHR, ppSHR, qpSHR, spSHR, ipSHR := calcGroup(shr1, false, un)

	workshop := make([]EP, 0, len(shr1)*3+2)
	for i := 0; i < 3; i++ {
		workshop = append(workshop, shr1...)
	}
	workshop = append(workshop,
		EP{N: 2, Pn: 100, Kv: 0.2, Tgphi: 3.0},
		EP{N: 2, Pn: 120, Kv: 0.8, Tgphi: -1},
	)
	kvGrW, neW, krW, ppW, qpW, spW, ipW := calcGroup(workshop, true, un)

	res := CalcResult{
		KvGrSHR: kvGrSHR, NeSHR: neSHR, KrSHR: krSHR,
		PpSHR: ppSHR, QpSHR: qpSHR, SpSHR: spSHR, IpSHR: ipSHR,
		KvGrW: kvGrW, NeW: neW, KrW: krW,
		PpW: ppW, QpW: qpW, SpW: spW, IpW: ipW,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

var indexTmpl = template.Must(template.New("i").Parse(`<!DOCTYPE html>
<html lang="uk">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Калькулятор електричних навантажень</title>
<style>
:root{--bg:#0f172a;--card:#1e293b;--brd:#334155;--acc:#38bdf8;--acc2:#818cf8;--tx:#e2e8f0;--mu:#94a3b8;--ok:#4ade80;--warn:#fbbf24}
*{box-sizing:border-box;margin:0;padding:0}
body{background:var(--bg);color:var(--tx);font-family:'Segoe UI',system-ui,sans-serif;min-height:100vh;padding:1.5rem 1rem}
h1{text-align:center;font-size:1.2rem;color:var(--acc);margin-bottom:1.6rem;line-height:1.5;font-weight:700}
.card{background:var(--card);border:1px solid var(--brd);border-radius:12px;padding:1.4rem;max-width:480px;margin:0 auto 1.2rem}
.field{margin-bottom:1.1rem}
.field label{display:block;font-size:.82rem;color:var(--mu);margin-bottom:.4rem}
.field input{width:100%;padding:.65rem .8rem;background:#0b1628;border:1px solid var(--brd);border-radius:8px;color:var(--tx);font-size:1rem;outline:none;transition:.15s}
.field input:focus{border-color:var(--acc)}
button.calc{width:100%;padding:.75rem;background:var(--acc);color:#0f172a;border:none;border-radius:10px;font-weight:700;font-size:1rem;cursor:pointer;margin-top:.4rem;letter-spacing:.02em;transition:.2s}
button.calc:hover{opacity:.85}
#results{display:none;max-width:480px;margin:0 auto}
.res-title{font-size:1rem;font-weight:700;color:var(--tx);margin-bottom:1rem}
.sec-label{font-size:.88rem;color:var(--acc2);font-weight:700;margin-bottom:.5rem}
.row{display:flex;justify-content:space-between;align-items:baseline;padding:.52rem 0;border-bottom:1px solid #1e2d40;font-size:.88rem}
.row:last-child{border-bottom:none}
.row .lbl{color:var(--tx);max-width:68%;line-height:1.4}
.row .val{color:var(--ok);font-weight:600;white-space:nowrap}
.divider{border:none;border-top:1px solid var(--brd);margin:.9rem 0}
</style>
</head>
<body>
<h1>Калькулятор електричних<br>навантажень</h1>
<div class="card">
  <div class="field">
    <label>Номінальна потужність ЕП (кВт):</label>
    <input type="number" id="pn1" step="any" value="21">
  </div>
  <div class="field">
    <label>Коефіцієнт використання:</label>
    <input type="number" id="kv6" step="any" value="0.22">
  </div>
  <div class="field">
    <label>Коефіцієнт реактивної потужності:</label>
    <input type="number" id="tg4" step="any" value="1.56">
  </div>
  <button class="calc" onclick="calculate()">Обрахувати</button>
</div>
<div id="results">
  <div class="card">
    <div class="res-title">Результати:</div>
    <div class="sec-label">Для ШР1–ШР3:</div>
    <div class="row"><span class="lbl">Груповий коефіцієнт використання:</span><span class="val" id="kvGrSHR"></span></div>
    <div class="row"><span class="lbl">Ефективна кількість ЕП:</span><span class="val" id="neSHR"></span></div>
    <div class="row"><span class="lbl">Розрахунковий коефіцієнт активної потужності:</span><span class="val" id="krSHR"></span></div>
    <div class="row"><span class="lbl">Розрахункове активне навантаження (кВт):</span><span class="val" id="ppSHR"></span></div>
    <div class="row"><span class="lbl">Розрахункове реактивне навантаження (кВАр):</span><span class="val" id="qpSHR"></span></div>
    <div class="row"><span class="lbl">Повна потужність (кВА):</span><span class="val" id="spSHR"></span></div>
    <div class="row"><span class="lbl">Розрахунковий груповий струм (А):</span><span class="val" id="ipSHR"></span></div>
    <hr class="divider">
    <div class="sec-label">Для цеху (шини 0,38 кВ ТП):</div>
    <div class="row"><span class="lbl">Груповий коефіцієнт використання:</span><span class="val" id="kvGrW"></span></div>
    <div class="row"><span class="lbl">Ефективна кількість ЕП:</span><span class="val" id="neW"></span></div>
    <div class="row"><span class="lbl">Розрахунковий коефіцієнт активної потужності:</span><span class="val" id="krW"></span></div>
    <div class="row"><span class="lbl">Розрахункове активне навантаження (кВт):</span><span class="val" id="ppW"></span></div>
    <div class="row"><span class="lbl">Розрахункове реактивне навантаження (кВАр):</span><span class="val" id="qpW"></span></div>
    <div class="row"><span class="lbl">Повна потужність (кВА):</span><span class="val" id="spW"></span></div>
    <div class="row"><span class="lbl">Розрахунковий груповий струм (А):</span><span class="val" id="ipW"></span></div>
  </div>
</div>
<script>
async function calculate() {
  const body = new URLSearchParams({
    pn1: document.getElementById('pn1').value,
    kv6: document.getElementById('kv6').value,
    tg4: document.getElementById('tg4').value,
  });
  const r = await fetch('/api/calc', {method:'POST', body});
  const d = await r.json();
  const set = (id, v) => document.getElementById(id).textContent = v;
  set('kvGrSHR', d.kvGrSHR); set('neSHR', d.neSHR);   set('krSHR', d.krSHR);
  set('ppSHR',   d.ppSHR);   set('qpSHR', d.qpSHR);   set('spSHR', d.spSHR);
  set('ipSHR',   d.ipSHR);
  set('kvGrW',   d.kvGrW);   set('neW',   d.neW);      set('krW',   d.krW);
  set('ppW',     d.ppW);     set('qpW',   d.qpW);      set('spW',   d.spW);
  set('ipW',     d.ipW);
  document.getElementById('results').style.display = 'block';
}
</script>
</body>
</html>`))

func indexHandler(w http.ResponseWriter, r *http.Request) {
	indexTmpl.Execute(w, nil)
}

func main() {
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/api/calc", calcHandler)
	log.Fatal(http.ListenAndServe(":8082", nil))
}
