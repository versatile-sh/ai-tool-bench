package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const longestMessage = 32 << 10

type talk struct {
	person  Person
	then    []string
	fixed   bool
	speak   Speaker
	out, in *os.File
	said    []string
	turns   []Exchanged
	last    bool
	limited bool
	err     error
}

func newTalk(person Person, then []string, speak Speaker, prompt string) (*talk, error) {
	out, in, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	t := &talk{person: person, then: then, fixed: len(then) > 0, speak: speak, out: out, in: in}
	if t.send(prompt); t.err != nil {
		t.close()
	}
	return t, t.err
}

func (t *talk) close() {
	t.hangUp()
	t.err = errors.Join(t.err, t.out.Close())
}

func (t *talk) hangUp() {
	if t.in != nil {
		t.err = errors.Join(t.err, t.in.Close())
		t.in = nil
	}
}

func (t *talk) send(text string) {
	raw, err := t.speak(text)
	if err == nil && len(raw) > longestMessage {
		err = fmt.Errorf("a message of %d bytes is too long", len(raw))
	}
	if err == nil {
		_, err = t.in.Write(append(raw, '\n'))
	}
	t.err = errors.Join(t.err, err)
}

func (t *talk) hear(e Event) {
	switch {
	case t.in == nil:
		return
	case e.Kind == Said:
		t.said = append(t.said, e.Text)
		return
	case e.Kind != End || e.Final == nil:
		return
	}
	if len(t.then) > 0 || t.fixed {
		t.follow(e.Final)
		return
	}
	now := Exchanged{Turn: len(t.turns) + 1, Agent: e.Final.Reply, Questions: t.person.Hear(e.Final.Reply)}
	if len(now.Questions) == 0 && len(t.said) > 1 {
		if earlier := t.person.Hear(strings.Join(t.said, "\n\n")); len(earlier) > 0 {
			now.Agent, now.Questions = strings.Join(t.said, "\n\n"), earlier
		}
	}
	t.said = nil
	if t.last || !e.Final.OK {
		now.Questions = []Exchange{}
		t.turns = append(t.turns, now)
		t.hangUp()
		return
	}
	parts := []string{}
	if len(now.Questions) > 0 {
		parts = append(parts, say(now.Questions))
	}
	t.limited = len(now.Questions) > 0 && now.Turn >= t.person.MaxTurns
	if len(now.Questions) == 0 || t.limited {
		parts, t.last = append(parts, strings.TrimSpace(t.person.Done)), true
	}
	now.Person = strings.Join(parts, "\n\n")
	t.turns = append(t.turns, now)
	t.send(now.Person)
}

func (t *talk) follow(final *Final) {
	now := Exchanged{Turn: len(t.turns) + 1, Agent: final.Reply, Questions: []Exchange{}}
	if len(t.then) == 0 || !final.OK {
		t.turns = append(t.turns, now)
		t.hangUp()
		return
	}
	now.Person, t.then = t.then[0], t.then[1:]
	t.turns = append(t.turns, now)
	t.send(now.Person)
}

// Dialogue counts what was said in a session with a person.
type Dialogue struct {
	File string `json:"file"`
	// Turns counts the messages of the agent, and Limited says that the person had to end the questions.
	Turns     int  `json:"turns"`
	Limited   bool `json:"turn_limit_reached"`
	Questions int  `json:"questions"`
	Neutral   int  `json:"neutral_answers"`
	// Facts are the facts that the agent got, each one once.
	Facts []string `json:"facts"`
}

func (row *Row) keepDialogue(guard *Guard, dir string, t *talk) error {
	raw, err := result.JSON(t.turns)
	if err != nil {
		return err
	}
	if guard.Check(raw) != nil {
		stream := filepath.Join(dir, row.Stream)
		row.withhold("the dialogue")
		return os.Remove(stream)
	}
	d := &Dialogue{File: row.folder() + "/dialogue.json", Turns: len(t.turns), Limited: t.limited, Facts: []string{}}
	given := map[string]bool{}
	for _, turn := range t.turns {
		for _, q := range turn.Questions {
			d.Questions++
			for _, id := range q.Gives {
				switch {
				case id == NeutralAnswer:
					d.Neutral++
				case id != ConfirmAnswer && !given[id]:
					given[id] = true
					d.Facts = append(d.Facts, id)
				}
			}
		}
	}
	row.Dialogue = d
	return guard.Write(filepath.Join(dir, d.File), raw)
}
