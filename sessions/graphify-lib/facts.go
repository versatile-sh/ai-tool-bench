package main

import "path"

// Function is one function of the repository; it repeats the one of internal/questions, because this program runs alone in a container.
type Function struct {
	Name  string `json:"name"`
	Owner string `json:"owner"`
	File  string `json:"file"`
	From  int    `json:"from"`
	To    int    `json:"to"`
	Calls []int  `json:"calls"`
	Plain bool   `json:"plain"`
	Twin  bool   `json:"twin"`
	Also  string `json:"also"`
	// Other are more names that a person can rightly give to the same place.
	Other []string `json:"other"`
}

// Facts are what a right answer of one job says.
type Facts struct {
	Kind       string     `json:"kind"`
	Repository string     `json:"repository"`
	Target     Function   `json:"target"`
	Need       []Function `json:"need"`
	Free       []Function `json:"free"`
	Wrong      []Function `json:"wrong"`
}

// Judged is what a free answer said; Faults are statements that the source refutes.
type Judged struct {
	Missing []string
	Faults  []string
	Ordered bool
}

func (f Function) full() string {
	if f.Owner == "" {
		return f.Name
	}
	return f.Owner + "." + f.Name
}

// String names a function and the file that defines it.
func (f Function) String() string {
	if f.Name == "" {
		return "code outside of functions in " + f.File
	}
	return f.full() + " in " + path.Base(f.File)
}
