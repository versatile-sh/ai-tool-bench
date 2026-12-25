package choice

import (
	"fmt"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func textOf(results []result.Result, arm result.Arm) (single *result.Result, side result.Arm, found bool) {
	test, name, _ := strings.Cut(arm.Pasted, "/")
	at := slices.IndexFunc(results, func(r result.Result) bool { return arm.Pasted != "" && r.ID == test })
	if at < 0 {
		return nil, result.Arm{}, false
	}
	of := slices.IndexFunc(results[at].Arms, func(a result.Arm) bool { return a.Name == name && sameWay(a, arm) })
	if of < 0 {
		return nil, result.Arm{}, false
	}
	return &results[at], results[at].Arms[of], true
}

func pastes(r *result.Result, way result.Arm) bool {
	return slices.ContainsFunc(r.Arms, func(arm result.Arm) bool { return arm.Pasted != "" && sameWay(arm, way) })
}

func keepsAll(results []result.Result, arm result.Arm) bool {
	if arm.Pasted == "" {
		return true
	}
	c, known := onItsOwn(results, arm)
	return known && lossless(c)
}

func onItsOwn(results []result.Result, arm result.Arm) (result.Comparison, bool) {
	single, side, found := textOf(results, arm)
	if !found {
		return result.Comparison{}, false
	}
	return compared(*single, side.Name, baseline(*single))
}

func (r *row) handedOver(results []result.Result) (reason, why string) {
	r.WholeJobs = r.of.ID
	price := cheaper(r.of, r.against)
	alone, known := onItsOwn(results, r.arm)
	if price == nil || !known {
		return result.NoQuality, "Nobody checked what is lost when only the text is compared."
	}
	saving := fmt.Sprintf("Whole jobs with Claude cost %.1f%% less in %d independent examples, and their quality held", -price.ChangePct, price.Examples)
	check, verdict := unsafe(alone)
	if verdict == "" {
		return result.Proven, saving + ". The shorter text leaves nothing out in the test " + r.Pasted + "."
	}
	r.Check = check
	parts := named(alone)
	if parts == nil {
		return result.NoQuality, saving + ", but in the test " + r.Pasted + " the shorter text leaves something out, and not all of it has a name."
	}
	r.Saving, r.Loss = price, &result.Loss{Words: words(parts), Parts: parts}
	return result.WithLoss, r.offer()
}
