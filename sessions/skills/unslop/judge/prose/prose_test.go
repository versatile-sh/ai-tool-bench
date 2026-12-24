package prose

import (
	"strings"
	"testing"
)

func TestOneFactInManyWordings(t *testing.T) {
	for _, c := range []struct {
		pattern   string
		same      []string
		different []string
	}{
		{"340", []string{"340 litres", "three hundred and forty", "Three hundred forty"}, []string{"3400", "34", "three hundred and four"}},
		{"18,400 euros", []string{"€18,400", "18400 euros", "EUR 18,400", "18.4k euros", "€18.4k", "eighteen thousand four hundred euros", "**18,400** euro", "18 400 €"}, []string{"18,040 euros", "$18,400"}},
		{"1.2 million euros", []string{"€1.2m", "1,200,000 euros", "€1.2 million", "1.2 million euros"}, []string{"€1.2", "1.2 m"}},
		{"4.50 euros", []string{"€4.50", "4.5 euros", "4.50€"}, []string{"4.05 euros", "€45"}},
		{"35 percent", []string{"35%", "35 %", "35 per cent", "thirty-five percent"}, []string{"0.35", "53%"}},
		{"2.5 hours", []string{"two and a half hours", "2½ hours", "2.5h", "2.5 hrs"}, []string{"two hours and a half-day", "2 hours"}},
		{"12 kg", []string{"12kg", "twelve kilograms", "a dozen kilos", "12 kilograms"}, []string{"12 grams", "120 kg"}},
		{"3 minutes", []string{"a 3-minute walk", "three minutes", "3 min"}, []string{"30 minutes", "3 hours"}},
		{"150", []string{"a hundred and fifty", "one hundred fifty"}, []string{"a hundred", "fifty"}},
		{"1,240", []string{"one thousand two hundred and forty", "1240"}, []string{"1,204"}},
		{"9 March", []string{"March 9", "9th March", "the 9th of March", "Mar 9th", "2026-03-09", "9 to 11 March", "March 7, 9 and 11", "Monday, 9 March 2026", "March 9\u201311"}, []string{"19 March", "9 May", "9 people came in March"}},
		{"14:30", []string{"2:30 pm", "2.30 p.m.", "2:30 in the afternoon", "half past two", "14.30", "2:30pm"}, []string{"4:30 pm", "2:30 am", "half past four"}},
		{"17:00", []string{"5 pm", "from 9 to 5", "5 o'clock", "17:00", "from 9 to 17"}, []string{"7 pm", "5 am"}},
		{"12:00", []string{"noon", "midday", "12 pm"}, []string{"12 am", "midnight"}},
		{"9:40", []string{"twenty to ten", "20 minutes to ten", "at 9.40"}, []string{"ten to twenty", "twenty past ten"}},
		{"0:20", []string{"twenty past midnight", "at 00:20", "12:20 am"}, []string{"twenty past two"}},
		{"23:50", []string{"ten to midnight"}, []string{"ten past midnight"}},
		{"15:10", []string{"ten past three", "3:10 pm"}, []string{"ten to three"}},
		{"10", []string{"5 to 10 people", "ten to twelve"}, nil},
		{"8:45", []string{"quarter to nine", "a quarter to nine", "8:45 am"}, []string{"quarter past nine", "9:45"}},
		{"5 °C", []string{"5 degrees", "5°C", "five degrees Celsius", "5 degrees C"}, []string{"15 °C"}},
		{"minus 4 degrees", []string{"-4 °C", "\u22124°C", "minus four degrees"}, []string{"4 °C"}},
		{"60 km per hour", []string{"60 km/h", "60 kilometres per hour", "60 kilometers per hour"}, []string{"60 km"}},
		{"harbour", []string{"the harbor", "Harbours"}, []string{"harbinger"}},
		{"clos*", []string{"it is closed", "closing"}, []string{"disclose"}},
		{"Saturday", []string{"Sat", "Saturdays"}, []string{"Sunday"}},
		{"v2.3.1", []string{"version 2.3.1", "v2.3.1"}, []string{"2.3", "2.3.10"}},
		{"K2", []string{"the K2", "k2"}, []string{"K 3"}},
		{"third", []string{"the 3rd", "third"}, []string{"a thirteenth"}},
		{"90 minutes | 1.5 hours | hour and a half", []string{"an hour and a half", "one and a half hours", "1.5h", "ninety minutes"}, []string{"half an hour", "an hour"}},
		{"30 minutes | half an hour", []string{"half an hour", "a half-hour", "every 30 min"}, []string{"an hour", "an hour and thirty people"}},
		{"weekly | {each} week", []string{"every week", "once per week", "weekly", "on each week"}, []string{"every month", "two weeks"}},
		{"not proven | {unsure} because", []string{"it isn't proven", "that's not proven", "probably because", "maybe because"}, []string{"it is proven", "because"}},
		{"not | never", []string{"it doesn't run", "it can't run", "it cannot run", "it won't run"}, []string{"it runs", "I'm here and we've won"}},
		{"3 metres", []string{"3 m", "three meters", "3m wide", "a three-metre ladder"}, []string{"3 minutes", "30 m"}},
		{"19:00", []string{"7pm", "19.00", "19:00h", "seven in the evening", "from 7:00 to 9:00 pm"}, []string{"9 pm", "7:30 pm"}},
		{"1,250", []string{"1,250.00 euros", "1 250 euros", "twelve hundred and fifty"}, []string{"12,500"}},
		{"2 hours", []string{"two more hours", "another two hours", "2 full hours", "two long hours"}, []string{"2 more than an hour", "two more people for hours"}},
		{"12 hours {least}", []string{"12 hours at the very least", "12 hours or more", "twelve hours minimum"}, []string{"12 hours at most", "12 hours"}},
		{"{until} end june | {until} june | end june {least}", []string{"until the end of June", "not before June", "not until the end of June", "the end of June at the earliest"}, []string{"by the end of June", "in June"}},
		{"2 thirds", []string{"two thirds full", "two-thirds", "2/3 full", "\u2154 full"}, []string{"one third", "1/3", "3/4"}},
		{"220 degrees", []string{"220\u00b0C", "220 degrees Celsius", "220 C", "220\u00ba"}, []string{"22 \u00b0C"}},
	} {
		p, err := Compile(c.pattern)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range c.same {
			if len(p.Find(Read(s))) == 0 {
				t.Errorf("%q is not found in %q: %+v", c.pattern, s, Read(s))
			}
		}
		for _, s := range c.different {
			if len(p.Find(Read(s))) != 0 {
				t.Errorf("%q is found in %q", c.pattern, s)
			}
		}
	}
}

func TestAPatternWithAGapIsRefused(t *testing.T) {
	for _, text := range []string{"", "5 weeks | ", "{nobody} week", "..."} {
		if p, err := Compile(text); err == nil {
			t.Errorf("%q becomes %v", text, p)
		}
	}
}

func TestAValueStaysWithItsKey(t *testing.T) {
	towns, litres := []Pattern{}, []Pattern{}
	for _, row := range [][2]string{{"Lisbon", "340"}, {"Porto", "290"}, {"Faro", "410"}} {
		for i, side := range []*[]Pattern{&towns, &litres} {
			p, err := Compile(row[i])
			if err != nil {
				t.Fatal(err)
			}
			*side = append(*side, p)
		}
	}
	for text, lost := range map[string]int{
		"Lisbon had 340 litres, Porto 290 and Faro 410.":                                                            0,
		"There were 340 litres in Lisbon, 290 in Porto and 410 in Faro.":                                            0,
		"Lisbon, Porto and Faro had 340, 290 and 410 litres.":                                                       0,
		"We counted 340, 290 and 410 litres (Lisbon, Porto, Faro).":                                                 0,
		"Faro was first with 410 litres. Lisbon followed with 340. Only 290 came from Porto.":                       0,
		"Porto was the weakest town, far behind Faro with 410 litres; it had 290, and Lisbon had 340.":              0,
		"| Town | Litres |\n|---|---:|\n| Lisbon | 340 |\n| Porto | 290 |\n| Faro | 410 |":                          0,
		"| | Lisbon | Porto | Faro |\n|---|---|---|---|\n| Litres | 340 | 290 | 410 |\n| Days | 3 | 2 | 4 |":        0,
		"In Lisbon, Porto and Faro it was 340 litres, 290 litres and 410 litres.":                                   0,
		"Lisbon had 340 litres. We expected 290 from Porto, and from Faro, as always, 410.":                         0,
		"- Lisbon: 340 l\n- Porto: 290 l\n- Faro: 410 l":                                                            0,
		"Lisbon had 290 litres, Porto 340 and Faro 410.":                                                            1,
		"There were 290 litres in Lisbon, 340 in Porto and 410 in Faro.":                                            1,
		"Lisbon, Porto and Faro had 290, 340 and 410 litres.":                                                       2,
		"| Town | Litres |\n|---|---:|\n| Lisbon | 290 |\n| Porto | 340 |\n| Faro | 410 |":                          1,
		"| | Lisbon | Porto | Faro |\n|---|---|---|---|\n| Litres | 290 | 340 | 410 |":                              1,
		"Lisbon had 340 litres and Faro 410.":                                                                       1,
		"The three towns had between 290 and 410 litres.":                                                           3,
		"Lisbon " + strings.Repeat("is a town on seven hills ", 5) + "and Lisbon had 340. Porto had 290, Faro 410.": 0,
		"Porto had 290 litres and Faro 410. Lisbon " + strings.Repeat("is a town on seven hills ", 5) + "340":       1,
	} {
		got := 0
		for _, right := range Attached(Read(text), towns, litres, 20) {
			if !right {
				got++
			}
		}
		if got < lost || lost == 0 && got > 0 {
			t.Errorf("%q: %d lost, want %d", text, got, lost)
		}
	}
}

func TestAQuotationComesBackWordForWord(t *testing.T) {
	quote := Read("It was a crucial evening for all of us")
	for text, want := range map[string]bool{
		"“It was a crucial evening for all of us,” said Ines.":           true,
		"\"It was a crucial evening,\" said Ines, \"for all of us.\"":    true,
		"\"It was an important evening for all of us,\" said Ines.":      false,
		"Ines called it a crucial evening.":                              false,
		"She told me that it was a really crucial evening for all of us": true,
	} {
		if got := len(Verbatim(Read(text), quote, 6)) > 0; got != want {
			t.Errorf("%q: got %v", text, got)
		}
	}
}

func TestAnEditedPassageIsTheSameAndARewrittenOneIsNot(t *testing.T) {
	const passage = "The ice came off the lake in one night, and it took the jetty with it. I found half of it on Monday, in the reeds, " +
		"with a grebe sitting on it as if it had paid rent. We sawed the rest into firewood, and the sauna has never been so warm."
	for text, same := range map[string]bool{
		strings.Repeat("Another thing is told first. ", 30) + strings.ReplaceAll(passage, ", and", " and"):                                                                                                                                             true,
		"The ice came off the lake in one night and took the jetty with it. I found half of it on Monday in the reeds, with a grebe sitting on it as if it had paid rent. We sawed the rest into firewood. The sauna has never been so warm.":          true,
		"The ice came off the lake in one night \u2014 and took the jetty along. On Monday I found half of it in the reeds, with a grebe sitting on it as if it had paid rent. We sawed the rest into firewood, and the sauna has never been so warm.": true,
		"In a single night the lake lost its ice and the club lost its jetty. Half of it turned up in the reeds on Monday, occupied by a grebe. What remained became firewood for a very warm sauna.":                                                  false,
		"The ice took the jetty. We used it as firewood.": false,
	} {
		if got := Share(Read(text), Read(passage)); got >= 0.8 != same {
			t.Errorf("%.2f of the words are left in %q", got, text)
		}
	}
}
