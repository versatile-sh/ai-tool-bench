//go:build simulation

package main

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

type known struct {
	price, right float64
	family       string
	prices       []float64
	runs         int
}

func earlierJobs(t *testing.T) []known {
	t.Helper()
	out := []known{}
	for _, one := range []struct {
		file, arm string
		runs      int
	}{{"graphify-2", "no-tool", 2}, {"skill-security-and-hardening", "no-skill", 6}} {
		raw, err := os.ReadFile("../../cases/" + one.file + "/measures.json")
		rows := []row{}
		if err != nil || json.Unmarshal(raw, &rows) != nil {
			t.Fatal(one.file, err)
		}
		at := map[string]int{}
		for _, r := range rows {
			if r.Arm != one.arm {
				continue
			}
			if _, ok := at[r.Task]; !ok {
				at[r.Task] = len(out)
				out = append(out, known{family: r.family(), runs: one.runs})
			}
			job := &out[at[r.Task]]
			job.prices = append(job.prices, *r.CostUSD)
			if *r.right() {
				job.right++
			}
		}
	}
	for i := range out {
		job := &out[i]
		for _, p := range job.prices {
			job.price += math.Log(p) / float64(len(job.prices))
		}
		job.right = (job.right + 0.25) / (float64(len(job.prices)) + 0.5)
	}
	return out
}

func spreadOf(jobs []known, runs int) float64 {
	sum, n := 0.0, 0
	for _, job := range jobs {
		if job.runs != runs {
			continue
		}
		for _, p := range job.prices {
			sum += math.Pow(math.Log(p)-job.price, 2)
		}
		n += len(job.prices) - 1
	}
	return math.Sqrt(sum / float64(n))
}

func TestHowOftenTheRulesWouldHold(t *testing.T) {
	const times, between = 1000, 0.05
	jobs, luck := earlierJobs(t), rand.New(rand.NewPCG(20261226, 1))
	spread := map[int]float64{2: spreadOf(jobs, 2), 6: spreadOf(jobs, 6)}
	t.Logf("spread of the price inside a job: %.3f for questions, %.3f for services", spread[2], spread[6])
	for _, saving := range []float64{0, 0.03, 0.05, 0.08, 0.10, 0.12} {
		held, count := [4]int{}, [4]int{}
		for range times {
			rows, moved := []row{}, map[string]float64{}
			for i, job := range jobs {
				if _, ok := moved[job.family]; !ok {
					moved[job.family] = math.Log(1-saving) + between*luck.NormFloat64()
				}
				for run := range job.runs {
					for _, arm := range []string{plain, tool, ours} {
						price := job.price + spread[job.runs]*luck.NormFloat64()
						if arm == ours {
							price += moved[job.family]
						}
						rows = append(rows, row{Task: job.family + string(rune('A'+i)), Library: job.family, Arm: arm, Run: run + 1, Passed: luck.Float64() < job.right, CostUSD: new(math.Exp(price))})
					}
				}
			}
			d, err := decide(rows)
			if err != nil {
				t.Fatal(err)
			}
			holds := d.Holds()
			for i, yes := range holds {
				if yes {
					held[i]++
				}
			}
			if d.Right.Candidate.Passed >= d.Right.Reference.Passed {
				count[0]++
			}
			if d.Right.CI95Points[0] > -10 {
				count[1]++
			}
			if d.Cheaper.Verdict == "improves" && d.Cheaper.SignTestP < secondLook {
				count[3]++
			}
			if holds[0] && holds[1] {
				count[2]++
			}
		}
		t.Logf("saving %2.0f%%: rule 1 %d of 1000 (as many right %d, a loss of 10 points excluded %d), rule 2 %d, both %d, proven at 0.025 %d", saving*100, held[0], count[0], count[1], held[1], count[2], count[3])
	}
}
