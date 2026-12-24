package prose

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var months = []string{
	"january", "february", "march", "april", "may", "june", "july", "august", "september", "october", "november", "december",
}

var weekdays = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

var longer = map[string]string{
	"jan": "january", "feb": "february", "mar": "march", "apr": "april", "jun": "june", "jul": "july", "aug": "august",
	"sep": "september", "sept": "september", "oct": "october", "nov": "november", "dec": "december",
	"mon": "monday", "tue": "tuesday", "tues": "tuesday", "wed": "wednesday", "thu": "thursday", "thur": "thursday",
	"thurs": "thursday", "fri": "friday", "sat": "saturday", "sun": "sunday",
}

var ones = []string{
	"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen",
	"fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen",
}

var tens = []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}

var ordinals = []string{
	"", "first", "second", "third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth", "tenth", "eleventh", "twelfth",
	"thirteenth", "fourteenth", "fifteenth", "sixteenth", "seventeenth", "eighteenth", "nineteenth", "twentieth",
}

var larger = map[string]float64{"hundred": 100, "thousand": 1e3, "k": 1e3, "million": 1e6, "m": 1e6, "billion": 1e9, "bn": 1e9}

var units = map[string]string{
	"h": "hour", "hr": "hour", "hrs": "hour", "min": "minute", "mins": "minute", "s": "second", "sec": "second", "secs": "second",
	"ms": "millisecond", "m": "metre", "km": "kilometre", "cm": "centimetre", "mm": "millimetre", "g": "gram", "kg": "kilogram",
	"kilo": "kilogram", "kilos": "kilogram", "l": "litre", "ml": "millilitre", "t": "tonne", "ha": "hectare", "w": "watt",
	"kw": "kilowatt", "v": "volt", "kb": "kilobyte", "mb": "megabyte", "gb": "gigabyte", "yr": "year", "yrs": "year",
}

func figure(text string) Word {
	bare := strings.ReplaceAll(text, ",", "")
	v, err := strconv.ParseFloat(bare, 64)
	if err != nil {
		return Word{Lower: text, Forms: []string{text}}
	}
	w := count(text, v)
	if hour, minute, ok := strings.Cut(bare, "."); ok && len(minute) == 2 && len(hour) <= 2 {
		w.Forms = append(w.Forms, moments(hour+":"+minute)...)
	}
	return w
}

func ordinal(digits string) Word {
	w := figure(digits)
	if n, err := strconv.Atoi(digits); err == nil && n > 0 && n < len(ordinals) {
		w.Forms = append(w.Forms, ordinals[n])
	}
	return w
}

func count(lower string, v float64) Word {
	forms := []string{strconv.FormatFloat(v, 'f', -1, 64)}
	if v == float64(int(v)) && v >= 0 && v <= 24 {
		forms = append(forms, moments(forms[0]+":00")...)
	}
	return Word{Lower: lower, Forms: forms, Value: &v}
}

func moment(clock, half string) string {
	hour, minute, ok := strings.Cut(strings.Replace(clock, ".", ":", 1), ":")
	if !ok {
		minute = "00"
	}
	h, _ := strconv.Atoi(hour)
	h %= 12
	if half == "p" {
		h += 12
	}
	return "at " + strconv.Itoa(h) + ":" + minute
}

func moments(clock string) []string {
	hour, minute, _ := strings.Cut(clock, ":")
	h, _ := strconv.Atoi(hour)
	out := []string{"at " + strconv.Itoa(h) + ":" + minute}
	if h <= 12 {
		out = append(out, "at "+strconv.Itoa((h+12)%24)+":"+minute)
	}
	return out
}

func readings(lower string) []string {
	forms := []string{stem(lower)}
	if long := longer[lower]; long != "" {
		forms = append(forms, stem(long))
	}
	if n := slices.Index(ordinals, lower); n > 0 {
		forms = append(forms, strconv.Itoa(n))
	}
	return forms
}

func numerals(in []Word) []Word {
	out := make([]Word, 0, len(in))
	for len(in) > 0 {
		v, used := numeral(in)
		w := in[0]
		if used > 1 || used == 1 && w.Value == nil {
			spelled := []string{}
			for _, part := range in[:used] {
				spelled = append(spelled, part.Lower)
			}
			w = count(strings.Join(spelled, " "), v)
			w.Quiet = in[0].Quiet
		}
		out, in = append(out, w), in[max(used, 1):]
	}
	return out
}

func numeral(in []Word) (v float64, used int) {
	at := func(i int) string {
		if i < len(in) {
			return in[i].Lower
		}
		return ""
	}
	digits := in[0].Value != nil
	article := func(i int) bool { return at(i) == "a" || at(i) == "an" }
	round := func(i int) bool { return len(at(i)) > 2 && larger[at(i)] > 0 || at(i) == "dozen" }
	switch {
	case digits:
		v, used = *in[0].Value, 1
	case at(0) == "half" && article(1) && round(2):
		v, used = 0.5, 2
	case article(0) && round(1):
		v, used = 1, 1
	default:
		v, used = belowHundred(at)
	}
	if used == 0 {
		return 0, 0
	}
	total := 0.0
	for {
		next, skip := at(used), 0
		if next == "and" {
			skip = 1
		}
		more, n := belowHundred(func(i int) string { return at(used + skip + i) })
		switch {
		case next == "dozen":
			return v * 12, used + 1
		case next == "and" && article(used+1) && at(used+2) == "half":
			v, used = v+0.5, used+3
		case next == "hundred":
			v, used = v*100, used+1
		case next == "k" && in[used-1].Value == nil, next == "m" && !slices.Contains([]string{"euros", "dollars", "pounds"}, at(used+1)):
			return total + v, used
		case larger[next] > 0:
			total, v, used = total+v*larger[next], 0, used+1
		case n > 0 && !digits && int(v)%100 == 0 && total+v >= 100:
			v, used = v+more, used+skip+n
		default:
			return total + v, used
		}
	}
}

func belowHundred(at func(int) string) (v float64, used int) {
	if n := slices.Index(tens, at(0)); n > 1 {
		for _, names := range [][]string{ones, ordinals} {
			if one := slices.Index(names, at(1)); one > 0 && one < 10 {
				return float64(10*n + one), 2
			}
		}
		return float64(10 * n), 1
	}
	if n := slices.Index(ones, at(0)); n >= 0 {
		return float64(n), 1
	}
	return 0, 0
}

func clocks(in []Word) []Word {
	out := make([]Word, 0, len(in))
	for i := 0; i < len(in); i++ {
		w := in[i]
		if near := minutesFrom(in[i:]); w.Value != nil {
			w.Forms = append(w.Forms, near...)
		} else if near != nil {
			w.Forms, i = near, i+2
		}
		switch w.Lower {
		case "noon", "midday":
			w.Forms = append(w.Forms, "at 12:00")
		case "midnight":
			w.Forms = append(w.Forms, "at 0:00", "at 24:00")
		}
		out = append(out, w)
	}
	return out
}

func minutesFrom(in []Word) []string {
	if len(in) > 1 && in[0].Value != nil && in[1].Lower == "minutes" {
		in = append([]Word{in[0]}, in[2:]...)
	}
	if len(in) < 3 {
		return nil
	}
	minutes, hour := map[string]int{"quarter": 15, "half": 30}[in[0].Lower], map[string]int{"noon": 12, "midday": 12, "midnight": 24}[in[2].Lower]
	if v := in[0].Value; v != nil {
		minutes = int(*v)
	}
	if v := in[2].Value; v != nil {
		hour = int(*v)
	}
	switch {
	case minutes < 5 || minutes > 30 || minutes%5 != 0 || hour < 1 || hour > 12 && hour != 24:
		return nil
	case in[1].Lower == "past":
		return moments(fmt.Sprintf("%d:%02d", hour%24, minutes))
	case in[1].Lower == "to":
		return moments(fmt.Sprintf("%d:%02d", hour-1, 60-minutes))
	}
	return nil
}

func measure(w Word) bool {
	if slices.Contains([]string{"euro", "dollar", "pound", "percent", "degree"}, stem(w.Lower)) || units[w.Lower] != "" {
		return true
	}
	for _, unit := range units {
		if w.Forms[0] == stem(unit) {
			return true
		}
	}
	return false
}

func measures(in []Word) []Word {
	out, last := make([]Word, 0, len(in)), Word{}
	for i, w := range in {
		if last.Lower == "degrees" && slices.Contains([]string{"celsius", "centigrade", "c"}, w.Lower) {
			continue
		}
		counted := last.Value != nil && i+1 < len(in) && in[i+1].Lower != "than"
		if counted && slices.Contains([]string{"more", "further", "extra", "additional", "full", "whole", "long", "short"}, w.Lower) {
			continue
		}
		if unit := units[w.Lower]; unit != "" && (last.Value != nil || last.Lower == "per") {
			w.Forms = append([]string{stem(unit)}, w.Forms...)
		}
		out, last = append(out, w), w
	}
	return out
}
