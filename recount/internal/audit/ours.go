package audit

func ourOwn(audited []*auditor, all []*candidate) {
	for _, c := range all {
		if !c.arm.Ours || c.reason != "proven" {
			continue
		}
		if _, with, without := c.rightJobs(); !asOftenRight(with, without) {
			c.reason = "ours-fewer-right"
		} else if reason := c.besidesAll(audited, all); reason != "" {
			c.reason = reason
		}
		c.reason = c.arm.held(c.reason)
	}
}

func (s armSpec) held(reason string) string {
	if s.Ours && s.Waits != "" && reason == "proven" {
		return "ours-waits"
	}
	return reason
}

func asOftenRight(with, without tally) bool {
	return with.total > 0 && with.total == without.total && with.passed >= without.passed
}

func (c *candidate) besidesAll(audited []*auditor, all []*candidate) string {
	for _, other := range all {
		if other.arm.Ours || other == c || other.reason != "proven" || c.functionName() == "" || other.functionName() != c.functionName() {
			continue
		}
		if reason := c.besides(audited, other); reason != "" {
			c.behind = other.arm.Name
			return reason
		}
	}
	return ""
}

func (c *candidate) besides(audited []*auditor, other *candidate) string {
	reason := "ours-not-beside"
	for _, a := range audited {
		if a.spec.Function != "" && a.spec.Function != c.functionName() {
			continue
		}
		mine, theirs := a.changeOf(c.arm), a.changeOf(other.arm)
		if mine == nil || theirs == nil {
			continue
		}
		if *mine > *theirs {
			return "better-side"
		}
		reason = ""
	}
	return reason
}

func (a *auditor) changeOf(way armSpec) *float64 {
	if a.firstPart() {
		return nil
	}
	for _, arm := range a.arms {
		if arm.is(way) {
			if change := a.versus(arm.Name, a.reference()).saving().block.at("geomean_change_pct").number(); change != nil {
				return change
			}
		}
	}
	return nil
}
