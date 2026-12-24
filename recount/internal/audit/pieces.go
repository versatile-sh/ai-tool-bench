package audit

import (
	"regexp"
	"slices"
	"strings"
)

const (
	alphanumeric = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	blanks       = " \t\r"
	noAddress    = "/@(_"
)

var (
	startsWithDomain = regexp.MustCompile(`^(?:[A-Za-z0-9-]+\.)+[A-Za-z]{2,}`)
	columnBorder     = regexp.MustCompile(`\t| {2,}|[|│]`)
	columnEnds       = regexp.MustCompile(`^(?:\t|  | ?[|│]|[ \r]*$)`)
	aRelease         = regexp.MustCompile(`^(?i:v?\d+\.[\d.]*\d|latest|next)$`)
	commonEndings    = strings.Fields(`com org net edu gov info biz io dev app ai co me tv
		ar at au be br ca ch cl cn cz de dk ee es eu fi fr gr hr hu id ie il in ir is it jp kr lt lv mx my nl no nz
		pe pt ro ru se sg si sk th tr tw ua uk us uy vn za`)
)

type surroundings struct{ above, left, right, below string }

func namesAPersonInPieces(text string) bool {
	rows := strings.Split(text, "\n")
	for i, row := range rows {
		for at, sign := range row {
			if sign != '@' {
				continue
			}
			near := surroundings{left: row[:at], right: row[at+1:]}
			if i > 0 {
				near.above = rows[i-1]
			}
			if i+1 < len(rows) {
				near.below = rows[i+1]
			}
			if near.apart() || near.nameAbove() || near.restBelow() {
				return true
			}
		}
	}
	return false
}

func (s surroundings) apart() bool {
	left, right := strings.TrimRight(s.left, blanks), strings.TrimLeft(s.right, blanks)
	domain := wholeDomain(right)
	return (left != s.left || right != s.right) && common(domain) && named(left, domain)
}

func (s surroundings) nameAbove() bool {
	columns := columnBorder.Split(s.left, -1)
	domain := wholeDomain(s.right)
	if strings.ContainsAny(columns[len(columns)-1], alphanumeric+"@") || !common(domain) {
		return false
	}
	return slices.ContainsFunc(columnBorder.Split(s.above, -1), func(column string) bool {
		return named(strings.TrimRight(column, blanks), domain)
	})
}

func (s surroundings) restBelow() bool {
	first := hostSigns(s.right)
	after := s.right[len(first):]
	switch {
	case first == "" && strings.HasPrefix(after, " "):
	case !columnEnds.MatchString(after), aRelease.MatchString(first), startsWithDomain.FindString(first) == first && first != "":
		return false
	}
	for _, column := range columnBorder.Split(s.below, -1) {
		marks, rest := withoutMarks(column)
		domain := wholeDomain(first + rest)
		continued := strings.Contains(marks, ".") && strings.Trim(marks, ". ") == ""
		if len(domain) > len(first) && (first == "" || continued || common(domain)) && named(s.left, domain) {
			return true
		}
	}
	return false
}

func named(before, domain string) bool {
	start := len(before)
	for start > 0 && strings.IndexByte(alphanumeric+"._%+-", before[start-1]) >= 0 {
		start--
	}
	name := strings.TrimLeft(before[start:], "._%+-")
	if name == "" || start > 0 && before[start-1] == '@' {
		return false
	}
	return strings.IndexByte(alphanumeric, name[len(name)-1]) >= 0 && somebody(name, domain)
}

func withoutMarks(column string) (marks, rest string) {
	start := strings.IndexAny(column, alphanumeric+"@")
	if start < 0 {
		return column, ""
	}
	if start > 0 && column[start-1] == '.' {
		start--
	}
	return column[:start], column[start:]
}

func hostSigns(text string) string {
	end := strings.IndexFunc(text, func(r rune) bool { return !strings.ContainsRune(alphanumeric+".-", r) })
	if end < 0 {
		return text
	}
	return text[:end]
}

func wholeDomain(text string) string {
	signs := hostSigns(text)
	domain := startsWithDomain.FindString(signs)
	if domain == signs && len(signs) < len(text) && strings.IndexByte(noAddress, text[len(signs)]) >= 0 {
		return ""
	}
	return domain
}

func common(domain string) bool {
	return slices.Contains(commonEndings, strings.ToLower(domain[strings.LastIndexByte(domain, '.')+1:]))
}
