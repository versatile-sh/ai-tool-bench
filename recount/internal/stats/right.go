package stats

import "math"

// Spent is what the runs of one item used and how many of them were right.
type Spent struct {
	Used, Runs, Right float64
}

func (s Spent) total() float64 { return s.Used * s.Runs }

// Job is one item with both sides; items of one family are left out together.
type Job struct {
	Reference, Candidate Spent
	Family               string
}

// PerRight is what one right result takes on each side; a side without a right result is nil.
type PerRight struct {
	Reference, Candidate *float64
	Change, Low, High    *float64
	Families             int
	Words                string
}

// PerRightResult divides everything that was used by the right results and leaves out one family at a time.
func PerRightResult(jobs []Job) PerRight {
	families := map[string][]Job{}
	for i, job := range jobs {
		key := "family " + job.Family
		if job.Family == "" {
			key = "item " + string(rune(i))
		}
		families[key] = append(families[key], job)
	}
	result := PerRight{Families: len(families), Words: "not proven"}
	if result.Families < 6 {
		result.Words = "too few to tell"
	}
	result.Reference, result.Candidate = takes(jobs)
	if len(jobs) == 0 {
		result.Words = "no data"
		return result
	}
	if result.Reference == nil || result.Candidate == nil {
		result.Words = "no right result"
		return result
	}
	whole := math.Log(*result.Candidate / *result.Reference)
	result.Change = percentage(whole)
	if result.Families < 6 {
		return result
	}
	var without []float64
	for left := range families {
		var rest []Job
		for name, members := range families {
			if name != left {
				rest = append(rest, members...)
			}
		}
		reference, candidate := takes(rest)
		if reference == nil || candidate == nil {
			return result
		}
		without = append(without, math.Log(*candidate / *reference))
	}
	n := float64(len(without))
	reach := StudentPoint(len(without)-1) * math.Sqrt((n-1)/n*squares(without))
	result.Low, result.High = percentage(whole-reach), percentage(whole+reach)
	if Round(*result.High, 1) < 0 {
		result.Words = "less per right result"
	} else if Round(*result.Low, 1) > 0 {
		result.Words = "more per right result"
	}
	return result
}

func takes(jobs []Job) (*float64, *float64) {
	var reference, candidate Spent
	for _, job := range jobs {
		reference.Used += job.Reference.total()
		reference.Right += job.Reference.Right
		candidate.Used += job.Candidate.total()
		candidate.Right += job.Candidate.Right
	}
	return reference.each(), candidate.each()
}

func (s Spent) each() *float64 {
	if s.Right == 0 {
		return nil
	}
	each := s.Used / s.Right
	return &each
}

func percentage(log float64) *float64 {
	change := 100 * math.Expm1(log)
	return &change
}

func squares(values []float64) float64 {
	center, sum := 0.0, 0.0
	for _, value := range values {
		center += value / float64(len(values))
	}
	for _, value := range values {
		sum += (value - center) * (value - center)
	}
	return sum
}
