package stats

import "testing"

func TestStudentTMatchesSciPy(t *testing.T) {
	for _, c := range [][3]float64{
		{0.975, 1, 12.706204736},
		{0.975, 2, 4.302652730},
		{0.975, 3.5, 2.940088638},
		{0.975, 5, 2.570581836},
		{0.975, 38, 2.024394164},
		{0.975, 400, 1.965912343},
		{0.8, 5, 0.919543780},
		{0.8, 19, 0.860950550},
	} {
		if got := StudentT(c[0], c[1]); !near(got, c[2], 2e-9) {
			t.Errorf("%v with %v degrees: got %.9f want %.9f", c[0], c[1], got, c[2])
		}
	}
}
