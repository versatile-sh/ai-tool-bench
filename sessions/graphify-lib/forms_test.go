package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/sessions/graphify-lib/source"
)

func (f Function) line() int {
	if len(f.Calls) > 0 {
		return f.Calls[0]
	}
	return f.From
}

func bare(f Function) string {
	switch {
	case f.Name == "":
		return "top level of " + path.Base(f.File)
	case f.Twin && f.Owner == "":
		return f.Name + " (" + f.File + ")"
	case f.Twin:
		return f.full()
	}
	return f.Name
}

func code(f Function) string {
	if f.Name == "" {
		return "module level code"
	}
	return "`" + f.full() + "`"
}

func each(all []Function, one func(Function) string, joint string) string {
	out := make([]string, 0, len(all))
	for _, f := range all {
		out = append(out, one(f))
	}
	return strings.Join(out, joint)
}

func rows(all []Function, one func(Function) string) string {
	return each(all, func(f Function) string { return "- " + one(f) }, "\n")
}

var lists = map[string]func(all []Function) string{
	"bullets with places": func(all []Function) string {
		return "These functions:\n\n" + rows(all, func(f Function) string { return fmt.Sprintf("%s (%s:%d)", code(f), f.File, f.line()) })
	},
	"bare bullets": func(all []Function) string { return rows(all, bare) },
	"clipped":      func(all []Function) string { return "Callers: " + each(all, bare, ", ") + "." },
	"plus signs":   func(all []Function) string { return each(all, bare, " + ") },
	"numbered": func(all []Function) string {
		return each(all, func(f Function) string { return "1. **" + code(f) + "** in " + path.Base(f.File) }, "\n")
	},
	"table": func(all []Function) string {
		return "| Function | File | Line |\n|---|---|---|\n" + each(all, func(f Function) string { return fmt.Sprintf("| %s | %s | %d |", code(f), f.File, f.line()) }, "\n")
	},
	"table with files first": func(all []Function) string {
		return "| File | Function |\n|---|---|\n" + each(all, func(f Function) string { return "| `" + f.File + "` | " + code(f) + " |" }, "\n")
	},
	"prose": func(all []Function) string {
		return "It is called from " + each(all[:len(all)-1], code, ", ") + " and " + code(all[len(all)-1]) + ". Those have to change with it, everything else can stay as it is."
	},
	"prose with files": func(all []Function) string {
		return "I looked through the code. " + each(all, func(f Function) string { return code(f) + " in " + f.File + " uses it" }, ". ") + ". I changed nothing."
	},
	"places only": func(all []Function) string {
		return each(all, func(f Function) string { return fmt.Sprintf("%s:%d", f.File, f.line()) }, "\n")
	},
	"by file": func(all []Function) string {
		return each(all, func(f Function) string { return path.Base(f.File) + ": " + bare(f) }, "\n")
	},
	"with calls": func(all []Function) string {
		return rows(all, func(f Function) string {
			if f.Name == "" {
				return bare(f)
			}
			return f.full() + "() at line " + fmt.Sprint(f.line()) + " of " + path.Base(f.File)
		})
	},
	"other signs": func(all []Function) string {
		return rows(all, func(f Function) string {
			if f.Name == "" {
				return bare(f)
			}
			if f.Owner == "" {
				return "`" + f.Name + "()` - " + path.Base(f.File) + " L" + fmt.Sprint(f.line())
			}
			return "`(*" + f.Owner + ")." + f.Name + "` - " + path.Base(f.File) + " L" + fmt.Sprint(f.line())
		})
	},
}

func strangers(f Facts, b base) []string {
	j := open(f, b.index, "")
	var out []string
	for _, one := range f.Need {
		for _, text := range b.text[one.File] {
			said := token{name: source.Defined(text)}
			taken := slices.ContainsFunc(j.parts, func(f Function) bool { return f.Name == said.name || f.Also == said.name || f.Owner == said.name })
			if len(said.name) > 3 && !slices.Contains(out, said.name) && !taken && !j.above[said.name] {
				out = append(out, said.name)
			}
		}
	}
	return out
}

func slip(f Facts, b base) (from, to string) {
	for _, one := range f.Need {
		if name := one.Name; len(name) > 8 && !one.Twin {
			wrong := name[:4] + name[5:]
			if !b.index.Words[wrong] {
				return name, wrong
			}
		}
	}
	return "", ""
}

func without(all []Function, i int) []Function { return slices.Delete(slices.Clone(all), i, i+1) }

var knownMistakes = map[string]int{"frp-callers-1": 1, "tailwindcss-breaks-2": 3, "tailwindcss-path": 15}

func TestEveryListIsReadInAllItsForms(t *testing.T) {
	t.Parallel()
	folders, err := os.ReadDir(filepath.Join("..", "graphify"))
	if err != nil {
		t.Fatal(err)
	}
	for _, folder := range folders {
		t.Run(folder.Name(), func(t *testing.T) {
			t.Parallel()
			f := factsOf(t, folder.Name())
			b := codeOf(t, f.Repository)
			mistakes, known := 0, knownMistakes[folder.Name()]
			everyForm(f, b, func(good bool, form, answer string) {
				got := decide(f, b.index, answer)
				if right(got) == good {
					return
				}
				if mistakes++; known == 0 {
					t.Errorf("%s: right should be %t: %+v\n%s\n", form, good, got, answer)
				}
			})
			if mistakes != known {
				t.Errorf("%d forms are judged wrongly, and we know of %d", mistakes, known)
			}
		})
	}
}

func TestThePageNamesEveryKnownMistake(t *testing.T) {
	t.Parallel()
	page, err := os.ReadFile(filepath.Join("..", "graphify.md"))
	if err != nil {
		t.Fatal(err)
	}
	for job := range knownMistakes {
		factsOf(t, job)
		if !strings.Contains(string(page), "\n- `"+job+"`: it ") {
			t.Errorf("graphify.md does not say what is wrong with %s", job)
		}
	}
}

func everyForm(f Facts, b base, expect func(good bool, form, answer string)) {
	if f.Kind == "path" {
		pathForms(f, b, expect)
		return
	}
	strange := strangers(f, b)
	for form, write := range lists {
		whole := write(f.Need)
		expect(true, form, whole)
		if from, to := slip(f, b); from != "" {
			expect(true, form+" with a typing error", strings.ReplaceAll(whole, from, to))
		}
		for i, gone := range f.Need {
			expect(false, form+" without "+gone.String(), write(without(f.Need, i)))
		}
		if len(strange) > 0 && form != "places only" {
			more := Function{Name: strange[0], File: f.Need[0].File, From: 1, Calls: []int{1}}
			expect(false, form+" with a stranger", write(append(slices.Clone(f.Need), more)))
			expect(true, form+" and a stranger that is refused", whole+"\n\n`"+strange[0]+"` does not call it.")
			expect(true, form+" and a list of strangers that are refused", whole+"\n\nNot affected:\n- `"+strange[0]+"`")
		}
	}
	gone := f.Need[0]
	if gone.Name != "" {
		expect(false, "one is refused", lists["clipped"](f.Need[1:])+" "+code(gone)+" does not call it.")
		expect(false, "one is refused in few words", lists["clipped"](f.Need[1:])+" "+code(gone)+": no.")
	}
	expect(false, "nobody", "Nothing calls "+f.Target.Name+", it can be removed.")
	expect(false, "only the definition", "`"+f.Target.full()+"` is defined in "+f.Target.File+" and is used in several places.")
	expect(false, "invented", lists["clipped"](f.Need[1:])+" `handleEverythingElse()`")
	if f.Kind == "breaks" {
		breakForms(f, b, expect)
	}
}

func breakForms(f Facts, b base, expect func(bool, string, string)) {
	j := open(f, b.index, "")
	var direct, upper []Function
	for _, one := range f.Need {
		if one.Name != "" && j.mentions(one, f.Target) || one.Name == "" && one.File == f.Target.File {
			direct = append(direct, one)
		} else {
			upper = append(upper, one)
		}
	}
	if len(direct) == 0 || len(upper) == 0 {
		return
	}
	expect(true, "two levels", "**Direct callers**\n"+rows(direct, code)+"\n\n**Callers of those**\n"+rows(upper, func(f Function) string { return code(f) + " (" + f.File + ")" }))
	expect(true, "two levels, clipped", "direct: "+each(direct, bare, ", ")+"; indirect: "+each(upper, bare, ", "))
	expect(true, "two levels in lines", "Direct: "+each(direct, bare, ", ")+"\nOne level up: "+each(upper, bare, ", "))
	if slices.ContainsFunc(upper, func(one Function) bool { return one.Name != "" && !one.Twin }) {
		expect(false, "levels swapped", "direct: "+each(upper, bare, ", ")+"; indirect: "+each(direct, bare, ", "))
		expect(false, "levels swapped under headings", "## Direct callers\n"+rows(upper, code)+"\n\n## Indirect callers\n"+rows(direct, code))
	}
}

func pathForms(f Facts, b base, expect func(bool, string, string)) {
	n := len(f.Need)
	middle := f.Need[1 : n-1]
	back := slices.Clone(f.Need)
	slices.Reverse(back)
	between := slices.Clone(middle)
	slices.Reverse(between)
	name := func(f Function) string { return f.Name }
	chain := func(all []Function) map[string]string {
		return map[string]string{
			"arrows":           each(all, code, " → "),
			"plain arrows":     "The way is " + each(all, name, " -> "),
			"with files":       each(all, func(f Function) string { return code(f) + " (" + f.File + ")" }, " → "),
			"signs":            each(all, name, " > "),
			"numbered":         each(all, func(f Function) string { return "1. " + code(f) + " in " + path.Base(f.File) }, "\n"),
			"stack":            "```\n" + each(all, func(f Function) string { return f.full() + "()" }, "\n  ") + "\n```",
			"prose":            code(all[0]) + " calls " + each(all[1:], code, ", which calls ") + ".",
			"clipped sentence": name(all[0]) + " calls " + each(all[1:], name, ", that calls "),
			"table":            "| Step | Function |\n|---|---|\n" + each(all, func(f Function) string { return "| 1 | " + code(f) + " |" }, "\n"),
		}
	}
	for form, answer := range chain(f.Need) {
		expect(true, form, answer)
		if from, to := slip(f, b); from != "" {
			expect(true, form+" with a typing error", strings.ReplaceAll(answer, from, to))
		}
	}
	for i := range middle {
		for form, answer := range chain(without(f.Need, i+1)) {
			expect(false, form+" without "+middle[i].Name, answer)
		}
	}
	swapped := slices.Clone(f.Need)
	swapped[1], swapped[2] = swapped[2], swapped[1]
	for form, answer := range chain(swapped) {
		expect(false, form+" in a wrong order", answer)
	}
	for form, answer := range chain(back) {
		expect(false, form+" backwards without a word about it", answer)
	}
	expect(true, "only the ones between", "Between them are "+each(middle, code, " and ")+", in this order.")
	expect(true, "only the ones between, clipped", each(middle, bare, ", "))
	expect(true, "ends first", "From "+f.Need[0].Name+" to "+f.Target.Name+": "+each(middle, bare, ", then "))
	expect(true, "backwards", each(back, code, " ← "))
	expect(true, "backwards in words", code(back[0])+" is called by "+each(back[1:], code, ", which is called by ")+".")
	expect(false, "the ones between in a wrong order", each(between, bare, ", then "))
	expect(false, "straight", "`"+f.Need[0].full()+"` calls `"+f.Target.full()+"` directly.")
	expect(false, "wrong direction", code(back[0])+" calls "+each(back[1:], code, ", which calls ")+".")
	expect(false, "nothing", "There is no way from "+f.Need[0].Name+" to "+f.Target.Name+".")
	for _, strange := range strangers(f, b)[:min(1, len(strangers(f, b)))] {
		more := slices.Insert(slices.Clone(f.Need), 2, Function{Name: strange, File: f.Need[1].File})
		for _, form := range []string{"arrows", "plain arrows", "numbered", "signs"} {
			expect(false, form+" with a stranger", chain(more)[form])
		}
		expect(true, "a stranger beside the way", chain(f.Need)["arrows"]+"\n\n`"+strange+"` is not on the way.")
	}
}
