package main

import (
	"math"
	"net/http"
	"sort"
	"strconv"
)

// Model sama dengan data/Uji Test1.xlsx (SmartPLS): reflektif (mode A), path weighting, standardized, stop 1e-7.
var plsNames = []string{"AU", "CI", "EE", "IQ", "PA", "PE", "SB", "SQ", "US"}
var plsPaths = [][2]string{{"SQ", "US"}, {"IQ", "US"}, {"PA", "US"}, {"PA", "PE"}, {"PE", "CI"}, {"EE", "CI"}, {"US", "CI"}, {"CI", "AU"}, {"AU", "SB"}}

type plsSpec struct {
	blocks [][]int // indeks kolom indikator per konstruk
	pred   [][]int // prediktor tiap konstruk
	succ   [][]int
}

type plsFit struct {
	w      [][]float64
	scores [][]float64
	load   [][]float64
	beta   map[[2]int]float64
	r2     []float64
}

func mean(x []float64) float64 {
	s := 0.0
	for _, v := range x {
		s += v
	}
	return s / float64(len(x))
}
func sdev(x []float64) float64 {
	m, s := mean(x), 0.0
	for _, v := range x {
		s += (v - m) * (v - m)
	}
	return math.Sqrt(s / float64(len(x)-1))
}
func std(x []float64) []float64 {
	m, s := mean(x), sdev(x)
	if s == 0 {
		s = 1
	}
	o := make([]float64, len(x))
	for i, v := range x {
		o[i] = (v - m) / s
	}
	return o
}
func corr(a, b []float64) float64 {
	ma, mb, sab, saa, sbb := mean(a), mean(b), 0.0, 0.0, 0.0
	for i := range a {
		sab += (a[i] - ma) * (b[i] - mb)
		saa += (a[i] - ma) * (a[i] - ma)
		sbb += (b[i] - mb) * (b[i] - mb)
	}
	if saa == 0 || sbb == 0 {
		return 0
	}
	return sab / math.Sqrt(saa*sbb)
}

// inverse: Gauss-Jordan dengan pivot parsial.
func inverse(a [][]float64) [][]float64 {
	n := len(a)
	m := make([][]float64, n)
	for i := range m {
		m[i] = make([]float64, 2*n)
		copy(m[i], a[i])
		m[i][n+i] = 1
	}
	for c := 0; c < n; c++ {
		p := c
		for r := c + 1; r < n; r++ {
			if math.Abs(m[r][c]) > math.Abs(m[p][c]) {
				p = r
			}
		}
		m[c], m[p] = m[p], m[c]
		d := m[c][c]
		if math.Abs(d) < 1e-12 {
			d = 1e-12
		}
		for j := range m[c] {
			m[c][j] /= d
		}
		for r := 0; r < n; r++ {
			if r != c {
				f := m[r][c]
				for j := range m[r] {
					m[r][j] -= f * m[c][j]
				}
			}
		}
	}
	o := make([][]float64, n)
	for i := range o {
		o[i] = m[i][n:]
	}
	return o
}

// ols: regresi terstandar y pada kolom prediktor; mengembalikan beta dan R2.
func ols(preds [][]float64, y []float64) ([]float64, float64) {
	k := len(preds)
	if k == 0 {
		return nil, 0
	}
	R := make([][]float64, k)
	r := make([]float64, k)
	for i := range R {
		R[i] = make([]float64, k)
		for j := range R[i] {
			R[i][j] = corr(preds[i], preds[j])
		}
		r[i] = corr(preds[i], y)
	}
	inv := inverse(R)
	b := make([]float64, k)
	r2 := 0.0
	for i := range b {
		for j := range r {
			b[i] += inv[i][j] * r[j]
		}
		r2 += b[i] * r[i]
	}
	return b, r2
}

func buildSpec(codes [][]string, all []string) plsSpec {
	idx := map[string]int{}
	for i, c := range all {
		idx[c] = i
	}
	sp := plsSpec{blocks: make([][]int, len(plsNames)), pred: make([][]int, len(plsNames)), succ: make([][]int, len(plsNames))}
	for j := range plsNames {
		for _, c := range codes[j] {
			sp.blocks[j] = append(sp.blocks[j], idx[c])
		}
	}
	ci := map[string]int{}
	for i, n := range plsNames {
		ci[n] = i
	}
	for _, p := range plsPaths {
		sp.pred[ci[p[1]]] = append(sp.pred[ci[p[1]]], ci[p[0]])
		sp.succ[ci[p[0]]] = append(sp.succ[ci[p[0]]], ci[p[1]])
	}
	return sp
}

// runPLS: X berisi kolom indikator yang sudah standar.
func runPLS(X [][]float64, sp plsSpec) plsFit {
	m, n := len(sp.blocks), len(X[0])
	w := make([][]float64, m)
	Y := make([][]float64, m)
	outer := func(j int) {
		raw := make([]float64, n)
		for h, c := range sp.blocks[j] {
			for i := 0; i < n; i++ {
				raw[i] += w[j][h] * X[c][i]
			}
		}
		s := sdev(raw)
		if s == 0 {
			s = 1
		}
		for h := range w[j] {
			w[j][h] /= s
		}
		Y[j] = std(raw)
	}
	for j := range w {
		w[j] = make([]float64, len(sp.blocks[j]))
		for h := range w[j] {
			w[j][h] = 1
		}
		outer(j)
	}
	for it := 0; it < 3000; it++ {
		old := make([][]float64, m)
		for j := range w {
			old[j] = append([]float64(nil), w[j]...)
		}
		Z := make([][]float64, m)
		for j := 0; j < m; j++ {
			z := make([]float64, n)
			var betas []float64
			if len(sp.pred[j]) > 0 {
				ps := make([][]float64, len(sp.pred[j]))
				for i, k := range sp.pred[j] {
					ps[i] = Y[k]
				}
				betas, _ = ols(ps, Y[j])
			}
			for i, k := range sp.pred[j] {
				for t := 0; t < n; t++ {
					z[t] += betas[i] * Y[k][t]
				}
			}
			for _, k := range sp.succ[j] {
				e := corr(Y[j], Y[k])
				for t := 0; t < n; t++ {
					z[t] += e * Y[k][t]
				}
			}
			Z[j] = std(z)
		}
		for j := 0; j < m; j++ {
			for h, c := range sp.blocks[j] {
				s := 0.0
				for i := 0; i < n; i++ {
					s += X[c][i] * Z[j][i]
				}
				w[j][h] = s / float64(n-1)
			}
			outer(j)
		}
		d := 0.0
		for j := range w {
			for h := range w[j] {
				d = math.Max(d, math.Abs(w[j][h]-old[j][h]))
			}
		}
		if d < 1e-7 {
			break
		}
	}
	f := plsFit{w: w, scores: Y, load: make([][]float64, m), beta: map[[2]int]float64{}, r2: make([]float64, m)}
	for j := 0; j < m; j++ {
		f.load[j] = make([]float64, len(sp.blocks[j]))
		s := 0.0
		for h, c := range sp.blocks[j] {
			f.load[j][h] = corr(X[c], Y[j])
			s += f.load[j][h]
		}
		if s < 0 { // tanda arah konstruk: mayoritas loading positif
			for i := range Y[j] {
				Y[j][i] = -Y[j][i]
			}
			for h := range f.load[j] {
				f.load[j][h] = -f.load[j][h]
				w[j][h] = -w[j][h]
			}
		}
	}
	for j := 0; j < m; j++ {
		if len(sp.pred[j]) == 0 {
			continue
		}
		ps := make([][]float64, len(sp.pred[j]))
		for i, k := range sp.pred[j] {
			ps[i] = Y[k]
		}
		b, r2 := ols(ps, Y[j])
		f.r2[j] = r2
		for i, k := range sp.pred[j] {
			f.beta[[2]int{k, j}] = b[i]
		}
	}
	return f
}

// --- distribusi t (dua sisi) lewat incomplete beta ---
func betacf(a, b, x float64) float64 {
	const tiny = 1e-30
	qab, qap, qam := a+b, a+1, a-1
	c, d := 1.0, 1-qab*x/qap
	if math.Abs(d) < tiny {
		d = tiny
	}
	d = 1 / d
	h := d
	for m := 1; m <= 300; m++ {
		fm := float64(m)
		aa := fm * (b - fm) * x / ((qam + 2*fm) * (a + 2*fm))
		d = 1 + aa*d
		if math.Abs(d) < tiny {
			d = tiny
		}
		c = 1 + aa/c
		if math.Abs(c) < tiny {
			c = tiny
		}
		d = 1 / d
		h *= d * c
		aa = -(a + fm) * (qab + fm) * x / ((a + 2*fm) * (qap + 2*fm))
		d = 1 + aa*d
		if math.Abs(d) < tiny {
			d = tiny
		}
		c = 1 + aa/c
		if math.Abs(c) < tiny {
			c = tiny
		}
		d = 1 / d
		del := d * c
		h *= del
		if math.Abs(del-1) < 1e-12 {
			break
		}
	}
	return h
}
func ibeta(a, b, x float64) float64 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	la, _ := math.Lgamma(a + b)
	lb, _ := math.Lgamma(a)
	lc, _ := math.Lgamma(b)
	bt := math.Exp(la - lb - lc + a*math.Log(x) + b*math.Log(1-x))
	if x < (a+1)/(a+b+2) {
		return bt * betacf(a, b, x) / a
	}
	return 1 - bt*betacf(b, a, 1-x)/b
}
func tTwoTail(t, df float64) float64 {
	return ibeta(df/2, 0.5, df/(df+t*t))
}

type plsPath struct {
	From, To               string
	Beta, Mean, SD, T, P   float64
	CILow, CIHigh, F2, VIF float64
	Indirect               bool
}

func round(v float64) float64 { return math.Round(v*1e4) / 1e4 }

func adminPLS(w http.ResponseWriter, r *http.Request) {
	boot, _ := strconv.Atoi(r.URL.Query().Get("boot"))
	if boot <= 0 {
		boot = 5000
	}
	if boot > 10000 {
		boot = 10000
	}
	// indikator per konstruk
	ir, err := db.Query("SELECT code, construct FROM items ORDER BY code")
	if err != nil {
		serverError(w, err)
		return
	}
	defer ir.Close()
	codes := make([][]string, len(plsNames))
	var all []string
	ci := map[string]int{}
	for i, n := range plsNames {
		ci[n] = i
	}
	for ir.Next() {
		var c, k string
		if err := ir.Scan(&c, &k); err != nil {
			serverError(w, err)
			return
		}
		if j, ok := ci[k]; ok {
			codes[j] = append(codes[j], c)
		}
	}
	for j := range codes {
		sort.Strings(codes[j])
		all = append(all, codes[j]...)
	}
	// responden dengan jawaban lengkap
	ar, err := db.Query("SELECT respondent_id, item_code, value FROM answers")
	if err != nil {
		serverError(w, err)
		return
	}
	defer ar.Close()
	byR := map[int]map[string]float64{}
	for ar.Next() {
		var id int
		var c string
		var v float64
		if err := ar.Scan(&id, &c, &v); err != nil {
			serverError(w, err)
			return
		}
		if byR[id] == nil {
			byR[id] = map[string]float64{}
		}
		byR[id][c] = v
	}
	var rows []map[string]float64
	ids := []int{}
	for id := range byR {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		if len(byR[id]) == len(all) {
			rows = append(rows, byR[id])
		}
	}
	n := len(rows)
	if n < 30 {
		clientError(w, "Data lengkap kurang dari 30 responden, perhitungan PLS belum bisa dilakukan.")
		return
	}
	raw := make([][]float64, len(all))
	for c, code := range all {
		raw[c] = make([]float64, n)
		for i, rw := range rows {
			raw[c][i] = rw[code]
		}
	}
	X := make([][]float64, len(all))
	for c := range raw {
		X[c] = std(raw[c])
	}
	sp := buildSpec(codes, all)
	fit := runPLS(X, sp)
	m := len(plsNames)
	bt := runBoot(raw, sp, boot)

	// --- outer model ---
	type loadRow struct {
		Code, Construct string
		Loading, VIF    float64
		Cross           map[string]float64
		Boot            Stat
	}
	var loadings []loadRow
	for j := 0; j < m; j++ {
		k := len(sp.blocks[j])
		R := make([][]float64, k)
		for a := range R {
			R[a] = make([]float64, k)
			for b := range R[a] {
				R[a][b] = corr(X[sp.blocks[j][a]], X[sp.blocks[j][b]])
			}
		}
		inv := inverse(R)
		for h, c := range sp.blocks[j] {
			cross := map[string]float64{}
			for jj := 0; jj < m; jj++ {
				cross[plsNames[jj]] = round(corr(X[c], fit.scores[jj]))
			}
			lv := make([]float64, len(bt))
			for b := range bt {
				lv[b] = bt[b].load[j][h]
			}
			loadings = append(loadings, loadRow{all[c], plsNames[j], round(fit.load[j][h]), round(inv[h][h]), cross, bootStat(fit.load[j][h], lv, n)})
		}
	}
	type relRow struct {
		Name                              string
		Alpha, RhoA, RhoC, AVE, R2, R2Adj float64
		Items                             int
	}
	var rel []relRow
	for j := 0; j < m; j++ {
		k := float64(len(sp.blocks[j]))
		sum, sumSq, sumErr := 0.0, 0.0, 0.0
		for _, l := range fit.load[j] {
			sum += l
			sumSq += l * l
			sumErr += 1 - l*l
		}
		rb, cnt := 0.0, 0.0
		for a := 0; a < len(sp.blocks[j]); a++ {
			for b := a + 1; b < len(sp.blocks[j]); b++ {
				rb += corr(X[sp.blocks[j][a]], X[sp.blocks[j][b]])
				cnt++
			}
		}
		rb /= cnt
		Sb := make([][]float64, len(sp.blocks[j]))
		for a := range Sb {
			Sb[a] = make([]float64, len(sp.blocks[j]))
			for b := range Sb[a] {
				Sb[a][b] = corr(X[sp.blocks[j][a]], X[sp.blocks[j][b]])
			}
		}
		ra := rhoA(fit.w[j], Sb)
		alpha := k * rb / (1 + (k-1)*rb)
		adj := 0.0
		if kp := float64(len(sp.pred[j])); kp > 0 {
			adj = 1 - (1-fit.r2[j])*float64(n-1)/(float64(n)-kp-1)
		}
		rel = append(rel, relRow{plsNames[j], round(alpha), round(ra), round(sum * sum / (sum*sum + sumErr)), round(sumSq / k), round(fit.r2[j]), round(adj), len(sp.blocks[j])})
	}
	// Fornell-Larcker & HTMT
	fl := make([][]float64, m)
	htmt := make([][]float64, m)
	within := make([]float64, m)
	for j := 0; j < m; j++ {
		c, t := 0.0, 0.0
		for a := 0; a < len(sp.blocks[j]); a++ {
			for b := a + 1; b < len(sp.blocks[j]); b++ {
				c += math.Abs(corr(X[sp.blocks[j][a]], X[sp.blocks[j][b]]))
				t++
			}
		}
		within[j] = c / t
	}
	for a := 0; a < m; a++ {
		fl[a] = make([]float64, m)
		htmt[a] = make([]float64, m)
		for b := 0; b < m; b++ {
			if a == b {
				fl[a][b] = round(math.Sqrt(rel[a].AVE))
				continue
			}
			fl[a][b] = round(corr(fit.scores[a], fit.scores[b]))
			s := 0.0
			for _, i := range sp.blocks[a] {
				for _, k := range sp.blocks[b] {
					s += math.Abs(corr(X[i], X[k]))
				}
			}
			s /= float64(len(sp.blocks[a]) * len(sp.blocks[b]))
			htmt[a][b] = round(s / math.Sqrt(within[a]*within[b]))
		}
	}

	// --- jalur ---
	var paths []plsPath
	for _, p := range plsPaths {
		a, b := ci[p[0]], ci[p[1]]
		key := [2]int{a, b}
		bs := make([]float64, len(bt))
		for b := range bt {
			bs[b] = bt[b].beta[key]
		}
		sort.Float64s(bs)
		sd := sdev(bs)
		t := 0.0
		if sd > 0 {
			t = fit.beta[key] / sd
		}
		// f2: R2 tanpa prediktor ini
		var ps [][]float64
		for _, k := range sp.pred[b] {
			if k != a {
				ps = append(ps, fit.scores[k])
			}
		}
		_, r2ex := ols(ps, fit.scores[b])
		f2 := (fit.r2[b] - r2ex) / (1 - fit.r2[b])
		// VIF inner
		vif := 1.0
		if len(sp.pred[b]) > 1 {
			R := make([][]float64, len(sp.pred[b]))
			pos := 0
			for i, k := range sp.pred[b] {
				R[i] = make([]float64, len(sp.pred[b]))
				for jx, k2 := range sp.pred[b] {
					R[i][jx] = corr(fit.scores[k], fit.scores[k2])
				}
				if k == a {
					pos = i
				}
			}
			vif = inverse(R)[pos][pos]
		}
		paths = append(paths, plsPath{From: p[0], To: p[1], Beta: round(fit.beta[key]), Mean: round(mean(bs)), SD: round(sd), T: round(t),
			P: round(tTwoTail(t, float64(n-1))), CILow: round(bs[int(0.025*float64(len(bs)))]), CIHigh: round(bs[int(0.975*float64(len(bs)))-0]), F2: round(f2), VIF: round(vif)})
	}

	// efek langsung / tidak langsung / total dengan bootstrap
	totOf := func(beta map[[2]int]float64) [][]float64 { return effectMatrix(beta, m) }
	T0 := totOf(fit.beta)
	Tb := make([][][]float64, len(bt))
	for b := range bt {
		Tb[b] = totOf(bt[b].beta)
	}
	type eff struct {
		From, To                string
		Direct, Indirect, Total Stat
	}
	var effects []eff
	for a := 0; a < m; a++ {
		for b := 0; b < m; b++ {
			if a == b || math.Abs(T0[b][a]) < 1e-9 {
				continue
			}
			dv, iv, tv := make([]float64, len(bt)), make([]float64, len(bt)), make([]float64, len(bt))
			for s := range bt {
				d := bt[s].beta[[2]int{a, b}]
				dv[s], tv[s], iv[s] = d, Tb[s][b][a], Tb[s][b][a]-d
			}
			d0 := fit.beta[[2]int{a, b}]
			effects = append(effects, eff{plsNames[a], plsNames[b], bootStat(d0, dv, n), bootStat(T0[b][a]-d0, iv, n), bootStat(T0[b][a], tv, n)})
		}
	}
	type spec struct {
		Path string
		Stat Stat
	}
	var specific []spec
	for _, p := range indirectPaths(sp) {
		label, prod := plsNames[p[0]], 1.0
		for i := 1; i < len(p); i++ {
			label += " → " + plsNames[p[i]]
			prod *= fit.beta[[2]int{p[i-1], p[i]}]
		}
		vals := make([]float64, len(bt))
		for s := range bt {
			v := 1.0
			for i := 1; i < len(p); i++ {
				v *= bt[s].beta[[2]int{p[i-1], p[i]}]
			}
			vals[s] = v
		}
		specific = append(specific, spec{label, bootStat(prod, vals, n)})
	}

	// model fit & blindfolding
	fitSat := fitIndices(X, sp, fit, func() [][]float64 {
		C := make([][]float64, m)
		for a := range C {
			C[a] = make([]float64, m)
			for b := range C[a] {
				C[a][b] = corr(fit.scores[a], fit.scores[b])
			}
		}
		return C
	}())
	fitEst := fitIndices(X, sp, fit, impliedLV(fit, sp))
	q2, q2ind := blindfold(raw, sp, plsNames, all, 7)

	jsonResponse(w, http.StatusOK, map[string]any{
		"n": n, "boot": boot, "names": plsNames, "loadings": loadings, "reliability": rel,
		"fornell_larcker": fl, "htmt": htmt, "paths": paths, "effects": effects,
		"specific": specific, "fit_saturated": fitSat, "fit_estimated": fitEst, "q2": q2, "q2_indicator": q2ind,
	})
}
