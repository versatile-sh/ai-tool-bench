package audit

func newestDay(audited []*auditor) string {
	day := ""
	for _, a := range audited {
		if one := a.result.at("harness", "date").text(); one > day {
			day = one
		}
	}
	return day
}

func (c *candidate) rightJobs() (test string, with, without tally) {
	test = c.jobs
	if test == "" {
		test = c.audited.report.Case
	}
	one := *c
	one.wholeJobs(c.all, func(a *auditor, shown *shownVerdict) bool {
		if a == c.audited && shown.arm == c.arm.Name && !a.firstPart() {
			test = a.report.Case
		}
		return true
	})
	one.wholeJobs(c.all, func(a *auditor, shown *shownVerdict) bool {
		if a.report.Case != test || a.firstPart() || a == c.audited && shown.arm != c.arm.Name {
			return true
		}
		for _, check := range shown.checks {
			if check.word != notAsked {
				with, without = a.sideTally(check.name, shown.arm), a.sideTally(check.name, shown.against)
				break
			}
		}
		return false
	})
	return test, with, without
}

func (c *candidate) compareRight(report *Report, entry node) {
	test, with, without := c.rightJobs()
	if with.total == 0 || with.total != without.total {
		if entry.has("right") {
			report.differ("%s: right jobs are published, and no complete recording has them", c.arm.Name)
		}
		return
	}
	right := entry.at("right")
	report.text(right.at("test"), test)
	report.number(right.at("with"), with.passed)
	report.number(right.at("without"), without.passed)
	report.number(right.at("of"), with.total)
}
