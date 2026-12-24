package stats

import "testing"

func exampleOfTheWeights() []WholeJob {
	var jobs []WholeJob
	for i, row := range [][4]float64{{9, 9, -20, -10}, {9, 8, -30, 0}, {8, 9, -10, 10}, {9, 9, -40, -20}, {7, 7, 10, 20}, {9, 7, -20, 0}} {
		jobs = append(jobs, WholeJob{
			Family: string(rune('A' + i)), Reference: Spent{Runs: 9, Right: row[0]}, Candidate: Spent{Runs: 9, Right: row[1]},
			ReferencePrice: 100, CandidatePrice: 100 + row[2], ReferenceMs: 50, CandidateMs: 50 + row[3]/2,
		})
	}
	return jobs
}

func TestTheExampleOfTheWeights(t *testing.T) {
	all := Weigh(exampleOfTheWeights())
	var each []float64
	for _, together := range all.Together {
		each = append(each, Percent(together))
	}
	nearAll(t, "each library", roundedAll(each), []float64{-8.4, -5, -6.6, -18, 6.7, 5.3})
	means := []float64{Typical(all.Attempts), Typical(all.Price), Typical(all.Time), Typical(all.Together)}
	nearAll(t, "the parts", roundedAll(means), []float64{4, -19.8, -0.8, -4.7})
	interval := Resample(all.Together).BootstrapT()
	nearAll(t, "the interval", roundedAll([]float64{interval.Low, interval.High}), []float64{-14.3, 6.2})
}

func TestJobsOfOneLibraryCountOnce(t *testing.T) {
	jobs := exampleOfTheWeights()[:3]
	jobs[0].Family, jobs[1].Family, jobs[2].Family = "one", "", ""
	jobs = append(jobs, jobs[0])
	jobs[3].CandidatePrice = 125
	all := Weigh(jobs)
	if len(all.Together) != 3 {
		t.Fatalf("%d libraries", len(all.Together))
	}
	near(t, "price of the library", all.Price[0], 0)
	near(t, "one share over all runs", all.Attempts[0], 0)
}

func roundedAll(values []float64) []float64 {
	short := make([]float64, len(values))
	for i, value := range values {
		short[i] = Round(value, 1)
	}
	return short
}
