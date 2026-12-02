package main

import (
	"math"
	"math/rand"
	"testing"
)

// eigenvalues harus konsisten dengan trace dan determinan.
func TestEigenvalues(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	n := 12
	A := make([][]float64, n)
	for i := range A {
		A[i] = make([]float64, n)
	}
	for k := 0; k < 30; k++ {
		v := make([]float64, n)
		for i := range v {
			v[i] = r.NormFloat64()
		}
		for i := range A {
			for j := range A {
				A[i][j] += v[i] * v[j]
			}
		}
	}
	tr, sl := 0.0, 0.0
	for i := range A {
		tr += A[i][i]
	}
	ev := eigenvalues(A)
	se := 0.0
	for _, e := range ev {
		se += e
		sl += math.Log(e)
	}
	if math.Abs(se-tr) > 1e-6 {
		t.Fatalf("trace %v != sum eig %v", tr, se)
	}
	if math.Abs(sl-logdet(A)) > 1e-6 {
		t.Fatalf("logdet %v != sum ln eig %v", logdet(A), sl)
	}
}
