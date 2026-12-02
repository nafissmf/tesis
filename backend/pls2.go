package main

import (
	"math"
	"math/rand"
	"runtime"
	"sort"
	"sync"
)

// ---------- bootstrap paralel ----------

type bootRes struct {
	beta map[[2]int]float64
	load [][]float64
}

func runBoot(raw [][]float64, sp plsSpec, B int) []bootRes {
	n := len(raw[0])
	out := make([]bootRes, B)
	jobs := make(chan int)
	var wg sync.WaitGroup
	for k := 0; k < runtime.NumCPU(); k++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				rng := rand.New(rand.NewSource(int64(20260101 + b))) // tiap sampel punya seed sendiri: hasil tetap sama
				idx := make([]int, n)
				for i := range idx {
					idx[i] = rng.Intn(n)
				}
				Xb := make([][]float64, len(raw))
				for c := range raw {
					col := make([]float64, n)
					for i, k := range idx {
						col[i] = raw[c][k]
					}
					Xb[c] = std(col)
				}
				fb := runPLS(Xb, sp)
				out[b] = bootRes{fb.beta, fb.load}
			}
		}()
	}
	for b := 0; b < B; b++ {
		jobs <- b
	}
	close(jobs)
	wg.Wait()
	return out
}

type Stat struct {
	Orig, Mean, SD, T, P, Lo, Hi float64
}

func bootStat(orig float64, vals []float64, n int) Stat {
	v := append([]float64(nil), vals...)
	sort.Float64s(v)
	sd := sdev(v)
	t := 0.0
	if sd > 0 {
		t = orig / sd
	}
	lo, hi := v[int(0.025*float64(len(v)))], v[int(0.975*float64(len(v)))-1]
	return Stat{round(orig), round(mean(v)), round(sd), round(t), round(tTwoTail(t, float64(n-1))), round(lo), round(hi)}
}

// semua lintasan dari a dengan >= 2 sisi (model acyclic)
func indirectPaths(sp plsSpec) [][]int {
	var res [][]int
	var dfs func(path []int)
	dfs = func(path []int) {
		last := path[len(path)-1]
		for _, nx := range sp.succ[last] {
			p := append(append([]int(nil), path...), nx)
			if len(p) >= 3 {
				res = append(res, p)
			}
			dfs(p)
		}
	}
	for s := range sp.succ {
		dfs([]int{s})
	}
	return res
}

func effectMatrix(beta map[[2]int]float64, m int) [][]float64 {
	IB := make([][]float64, m)
	for i := range IB {
		IB[i] = make([]float64, m)
		IB[i][i] = 1
	}
	for k, v := range beta {
		IB[k[1]][k[0]] -= v
	}
	return inverse(IB) // total[to][from] = inv - I (diagonal 1 diabaikan)
}

// ---------- rho_a (Dijkstra-Henseler) ----------
func rhoA(w []float64, S [][]float64) float64 {
	wtw, w4, num := 0.0, 0.0, 0.0
	for a := range w {
		wtw += w[a] * w[a]
		w4 += w[a] * w[a] * w[a] * w[a]
		for b := range w {
			if a != b {
				num += w[a] * w[b] * S[a][b]
			}
		}
	}
	den := wtw*wtw - w4
	if den == 0 {
		return 0
	}
	return wtw * wtw * num / den
}

// ---------- model fit ----------
func cholesky(A [][]float64) [][]float64 {
	n := len(A)
	L := make([][]float64, n)
	for i := range L {
		L[i] = make([]float64, n)
	}
	for i := 0; i < n; i++ {
		for j := 0; j <= i; j++ {
			s := A[i][j]
			for k := 0; k < j; k++ {
				s -= L[i][k] * L[j][k]
			}
			if i == j {
				if s < 1e-12 {
					s = 1e-12
				}
				L[i][j] = math.Sqrt(s)
			} else {
				L[i][j] = s / L[j][j]
			}
		}
	}
	return L
}
func logdet(A [][]float64) float64 {
	L, s := cholesky(A), 0.0
	for i := range L {
		s += 2 * math.Log(L[i][i])
	}
	return s
}

// eigenvalues simetris (Jacobi)
func eigenvalues(A [][]float64) []float64 {
	n := len(A)
	a := make([][]float64, n)
	for i := range a {
		a[i] = append([]float64(nil), A[i]...)
	}
	for sweep := 0; sweep < 100; sweep++ {
		off := 0.0
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				off += a[i][j] * a[i][j]
			}
		}
		if off < 1e-22 {
			break
		}
		for p := 0; p < n; p++ {
			for q := p + 1; q < n; q++ {
				if math.Abs(a[p][q]) < 1e-18 {
					continue
				}
				th := (a[q][q] - a[p][p]) / (2 * a[p][q])
				t := 1 / (math.Abs(th) + math.Sqrt(th*th+1))
				if th < 0 {
					t = -t
				}
				c := 1 / math.Sqrt(t*t+1)
				s := t * c
				for k := 0; k < n; k++ {
					akp, akq := a[k][p], a[k][q]
					a[k][p], a[k][q] = c*akp-s*akq, s*akp+c*akq
				}
				for k := 0; k < n; k++ {
					apk, aqk := a[p][k], a[q][k]
					a[p][k], a[q][k] = c*apk-s*aqk, s*apk+c*aqk
				}
			}
		}
	}
	ev := make([]float64, n)
	for i := range ev {
		ev[i] = a[i][i]
	}
	return ev
}

type FitIdx struct {
	SRMR, DULS, DG, Chi2, NFI float64
}

// order: urutan indikator = blok per konstruk (sama dengan kolom X)
func fitIndices(X [][]float64, sp plsSpec, fit plsFit, C [][]float64) FitIdx {
	p, n := len(X), len(X[0])
	S := make([][]float64, p)
	for i := range S {
		S[i] = make([]float64, p)
		for j := range S[i] {
			S[i][j] = corr(X[i], X[j])
		}
	}
	owner := make([]int, p)
	lam := make([]float64, p)
	for j, bl := range sp.blocks {
		for h, c := range bl {
			owner[c] = j
			lam[c] = fit.load[j][h]
		}
	}
	Sg := make([][]float64, p)
	ss, dul := 0.0, 0.0
	for i := range Sg {
		Sg[i] = make([]float64, p)
		for j := range Sg[i] {
			switch {
			case i == j:
				Sg[i][j] = 1
			case owner[i] == owner[j]:
				Sg[i][j] = lam[i] * lam[j]
			default:
				Sg[i][j] = lam[i] * lam[j] * C[owner[i]][owner[j]]
			}
			if j < i {
				d := S[i][j] - Sg[i][j]
				ss += d * d
				dul += d * d
			}
		}
	}
	srmr := math.Sqrt(ss / float64(p*(p+1)/2))
	// d_G
	L := cholesky(S)
	Li := inverse(L)
	M := make([][]float64, p)
	for i := range M {
		M[i] = make([]float64, p)
		for j := range M[i] {
			for a := 0; a < p; a++ {
				for b := 0; b < p; b++ {
					M[i][j] += Li[i][a] * Sg[a][b] * Li[j][b]
				}
			}
		}
	}
	dg := 0.0
	for _, e := range eigenvalues(M) {
		dg += math.Log(e) * math.Log(e)
	}
	dg /= 2
	// chi-square (ML) & NFI
	inv := inverse(Sg)
	tr := 0.0
	for i := 0; i < p; i++ {
		for j := 0; j < p; j++ {
			tr += inv[i][j] * S[j][i]
		}
	}
	F := logdet(Sg) - logdet(S) + tr - float64(p)
	chi := float64(n-1) * F
	chi0 := float64(n-1) * (-logdet(S))
	return FitIdx{round(srmr), round(dul), round(dg), round(chi), round(1 - chi/chi0)}
}

// korelasi antar-konstruk yang diimplikasikan model struktural
func impliedLV(fit plsFit, sp plsSpec) [][]float64 {
	m := len(sp.blocks)
	B := make([][]float64, m)
	psi := make([][]float64, m)
	for i := range B {
		B[i] = make([]float64, m)
		psi[i] = make([]float64, m)
	}
	var exo []int
	for j := 0; j < m; j++ {
		if len(sp.pred[j]) == 0 {
			exo = append(exo, j)
		} else {
			psi[j][j] = 1 - fit.r2[j]
		}
	}
	for _, a := range exo {
		for _, b := range exo {
			if a == b {
				psi[a][b] = 1
			} else {
				psi[a][b] = corr(fit.scores[a], fit.scores[b])
			}
		}
	}
	for k, v := range fit.beta {
		B[k[1]][k[0]] = v
	}
	IB := make([][]float64, m)
	for i := range IB {
		IB[i] = make([]float64, m)
		for j := range IB[i] {
			IB[i][j] = -B[i][j]
		}
		IB[i][i]++
	}
	T := inverse(IB)
	C := make([][]float64, m)
	for i := range C {
		C[i] = make([]float64, m)
		for j := range C[i] {
			for a := 0; a < m; a++ {
				for b := 0; b < m; b++ {
					C[i][j] += T[i][a] * psi[a][b] * T[j][b]
				}
			}
		}
	}
	// normalisasi ke korelasi (diagonal 1)
	D := make([][]float64, m)
	for i := range D {
		D[i] = make([]float64, m)
		for j := range D[i] {
			D[i][j] = C[i][j] / math.Sqrt(C[i][i]*C[j][j])
		}
	}
	return D
}

// ---------- blindfolding (Q2, cross-validated redundancy) ----------
type Q2Row struct {
	Name         string
	SSO, SSE, Q2 float64
}

func blindfold(raw [][]float64, sp plsSpec, names []string, all []string, D int) ([]Q2Row, map[string]float64) {
	n := len(raw[0])
	sse := make([]float64, len(sp.blocks))
	sso := make([]float64, len(sp.blocks))
	isse := make([]float64, len(raw))
	isso := make([]float64, len(raw))
	for d := 0; d < D; d++ {
		X := make([][]float64, len(raw))
		mu := make([]float64, len(raw))
		sd := make([]float64, len(raw))
		omit := make([][]bool, len(raw))
		for j, bl := range sp.blocks {
			for h, c := range bl {
				omit[c] = make([]bool, n)
				s, cnt := 0.0, 0
				for i := 0; i < n; i++ {
					if (i*len(bl)+h)%D == d {
						omit[c][i] = true
					} else {
						s += raw[c][i]
						cnt++
					}
				}
				col := make([]float64, n)
				for i := range col {
					if omit[c][i] {
						col[i] = s / float64(cnt)
					} else {
						col[i] = raw[c][i]
					}
				}
				mu[c], sd[c] = mean(col), sdev(col)
				X[c] = std(col)
			}
			_ = j
		}
		fb := runPLS(X, sp)
		for j, bl := range sp.blocks {
			if len(sp.pred[j]) == 0 {
				continue
			}
			yh := make([]float64, n)
			for _, k := range sp.pred[j] {
				b := fb.beta[[2]int{k, j}]
				for i := 0; i < n; i++ {
					yh[i] += b * fb.scores[k][i]
				}
			}
			for h, c := range bl {
				for i := 0; i < n; i++ {
					if !omit[c][i] {
						continue
					}
					xh := mu[c] + sd[c]*fb.load[j][h]*yh[i]
					e, o := raw[c][i]-xh, raw[c][i]-mu[c]
					sse[j] += e * e
					sso[j] += o * o
					isse[c] += e * e
					isso[c] += o * o
				}
			}
		}
	}
	var rows []Q2Row
	for j := range sp.blocks {
		if len(sp.pred[j]) == 0 {
			continue
		}
		rows = append(rows, Q2Row{names[j], round(sso[j]), round(sse[j]), round(1 - sse[j]/sso[j])})
	}
	ind := map[string]float64{}
	for j, bl := range sp.blocks {
		if len(sp.pred[j]) == 0 {
			continue
		}
		for _, c := range bl {
			ind[all[c]] = round(1 - isse[c]/isso[c])
		}
	}
	return rows, ind
}
