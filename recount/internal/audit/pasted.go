package audit

import "strings"

func (c *candidate) singleText(way armSpec) (*auditor, armSpec) {
	for _, a := range c.all {
		for _, arm := range a.arms {
			if way.Pasted != "" && way.Pasted == a.report.Case+"/"+arm.Name && arm.is(way) {
				return a, arm
			}
		}
	}
	return nil, armSpec{}
}

func (a *auditor) pastes(way armSpec) bool {
	for _, arm := range a.arms {
		if arm.Pasted != "" && arm.is(way) {
			return true
		}
	}
	return false
}

func (c *candidate) textAlone(way armSpec) *shownVerdict {
	a, arm := c.singleText(way)
	if a == nil {
		return &shownVerdict{}
	}
	return a.versus(arm.Name, a.reference())
}

func (c *candidate) functionName() string {
	if a, _ := c.singleText(c.arm); a != nil {
		return a.spec.Function + ", pasted"
	}
	if c.arm.Pasted != "" {
		return "a pasted text"
	}
	return c.audited.spec.Function
}

func (c *candidate) downloadHash() string {
	if a, arm := c.singleText(c.arm); a != nil {
		return a.hash(arm)
	}
	return c.audited.hash(c.arm)
}

func (c *candidate) judgePasted() {
	c.jobs = c.audited.report.Case
	shown := c.audited.versus(c.arm.Name, c.reference)
	alone := c.textAlone(c.arm)
	check, whole := alone.problem()
	named := !whole && c.lossWithAName(alone)
	switch {
	case !c.audited.cheaperIn(shown) || strings.TrimSpace(alone.state) == "":
		c.reason = "no-quality"
	case whole:
		c.reason = "proven"
	case named:
		c.reason, c.check, c.saving, c.where = "named-loss", check, shown, c.audited
	default:
		c.reason, c.check = "no-quality", check
	}
}
