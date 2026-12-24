package blind

import "testing"

func TestTheThirdReaderIsCountedWithTheOneItAgreesWith(t *testing.T) {
	decided := func(name string, some ...Reading) Decision {
		for i, reader := range []string{First, Second, Third}[:len(some)] {
			some[i].Reader = reader
		}
		d, open := decide(name, "job", some)
		if open {
			t.Fatalf("%s is not decided", name)
		}
		return d
	}
	all := Readings{Answers: []Decision{
		decided("both say the same", said(true, false), said(true, false)),
		decided("right or wrong, with the first", said(true, false), said(false, false), said(true, false)),
		decided("right or wrong, with the second", said(true, false), said(false, false), said(false, false)),
		decided("a remark, with the first", said(true, false), said(true, true), said(true, false)),
		decided("a remark, with the second", said(true, false), said(true, true), said(true, true)),
		decided("both, once with each", said(true, false), said(false, true), said(true, true)),
	}}
	if got, want := all.Thirds(), (Thirds{Answers: 6, Differed: 5, Verdict: Sided{2, 1}, Remark: Sided{1, 2}}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	for reader, want := range map[string]Counts{First: {6, 5, 6, 0}, Second: {6, 5, 3, 3}, "all": {6, 5, 5, 2}} {
		one := all
		if reader != "all" {
			one = all.Alone(reader)
		}
		if got := Count(one.Answers); got != want {
			t.Errorf("%s: got %+v, want %+v", reader, got, want)
		}
	}
	if all.Answers[1].Right != true {
		t.Error("asking what one reader says has changed the decision")
	}
}
