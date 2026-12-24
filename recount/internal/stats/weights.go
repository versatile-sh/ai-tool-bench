package stats

import "math"

// WholeJob is one job on both sides: judged runs, right runs, price and time.
type WholeJob struct {
	Family                      string
	Reference, Candidate        Spent
	ReferencePrice, ReferenceMs float64
	CandidatePrice, CandidateMs float64
}

// Weighted holds the logarithms of each library for the attempts, the price, the time and all together.
type Weighted struct {
	Attempts, Price, Time, Together []float64
}

// Weigh joins quality, price and time of each library with the weights 0.5, 0.3 and 0.2.
func Weigh(jobs []WholeJob) Weighted {
	var libraries [][]WholeJob
	known := map[string]int{}
	for _, job := range jobs {
		at, ok := known[job.Family]
		if !ok || job.Family == "" {
			at = len(libraries)
			known[job.Family] = at
			libraries = append(libraries, nil)
		}
		libraries[at] = append(libraries[at], job)
	}
	var all Weighted
	for _, library := range libraries {
		var reference, candidate Spent
		price, time, count := 0.0, 0.0, float64(len(library))
		for _, job := range library {
			reference.Runs, reference.Right = reference.Runs+job.Reference.Runs, reference.Right+job.Reference.Right
			candidate.Runs, candidate.Right = candidate.Runs+job.Candidate.Runs, candidate.Right+job.Candidate.Right
			price += math.Log(job.CandidatePrice/job.ReferencePrice) / count
			time += math.Log(job.CandidateMs/job.ReferenceMs) / count
		}
		attempts := math.Log(reference.rightShare() / candidate.rightShare())
		all.Attempts = append(all.Attempts, attempts)
		all.Price = append(all.Price, price)
		all.Time = append(all.Time, time)
		all.Together = append(all.Together, 0.5*attempts+0.3*price+0.2*time)
	}
	return all
}

func (s Spent) rightShare() float64 {
	return (s.Right + 0.5) / (s.Runs + 1)
}

// Typical returns the mean of logarithms as a percentage.
func Typical(logs []float64) float64 {
	return Percent(mean(logs))
}
