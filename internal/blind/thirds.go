package blind

import "slices"

// Thirds says how often the first two readers differed, and with which of them the third one agreed.
type Thirds struct {
	Answers, Differed int
	// Verdict has the differences about right or wrong, and Remark those about a false remark beside it.
	Verdict, Remark Sided
}

// Sided counts what the third reader decided by the reader with whom it agreed.
type Sided struct{ First, Second int }

func (s *Sided) add(first bool) {
	if first {
		s.First++
	} else {
		s.Second++
	}
}

// Thirds counts over all sides of a recording together.
func (r Readings) Thirds() (t Thirds) {
	t.Answers = len(r.Answers)
	for _, d := range r.Answers {
		if len(d.Readings) < 3 {
			continue
		}
		t.Differed++
		a, b, c := d.Readings[0], d.Readings[1], d.Readings[2]
		if a.Right != b.Right {
			t.Verdict.add(c.Right == a.Right)
		}
		if a.AlsoFalse != b.AlsoFalse {
			t.Remark.add(c.AlsoFalse == a.AlsoFalse)
		}
	}
	return t
}

// Alone returns the decisions as they would be if this reader had been right about every answer.
func (r Readings) Alone(reader string) Readings {
	r.Answers = slices.Clone(r.Answers)
	for i, d := range r.Answers {
		for _, one := range d.Readings {
			if one.Reader == reader {
				r.Answers[i].Right, r.Answers[i].AlsoFalse = one.Right, one.AlsoFalse
			}
		}
	}
	return r
}
