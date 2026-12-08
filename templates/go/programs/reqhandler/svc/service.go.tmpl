package svc

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/reqhandler/fakes"
	"github.com/yagihash/rivus-bench/programs/go/reqhandler/req"
)

// Result is what a service gives back to be answered.
type Result struct {
	Status int
	Body   string
	Push   string
}

// Service is what the entry talks to.
type Service interface {
	Handle(r req.Request) Result
}

// New returns the service that saves, or the one that answers from its cache when cached is set.
func New(repo *Repo, fs *fakes.FS, cached bool) Service {
	if cached {
		return &cache{}
	}
	return &saver{repo: repo, fs: fs}
}

type cache struct{}

func (c *cache) Handle(r req.Request) Result {
	return Result{Status: 200, Body: "cached " + strconv.Itoa(r.ID)}
}

type saver struct {
	repo *Repo
	fs   *fakes.FS
}

func (s *saver) Handle(r req.Request) Result {
	it := r.Item
	it.Note = s.fs.ReadAll("notes")
	if row, found := s.repo.Find(r.ID); found {
		total := {{layer "upd"}}s.repo.Update(row, it)
		return Result{Status: 200, Body: "updated " + strconv.Itoa(total), Push: "upd:" + it.Name}
	}
	{{layer "add"}}s.repo.Add(r.ID, it)
	return Result{Status: 201, Body: "created " + strconv.Itoa(r.ID) + " " + class(it.Note), Push: "new:" + it.Name + ":" + it.Note}
}

// class is the class of a note: the notes that the service knows get the same class as the others.
func class(note string) string {
	switch note {
	case "urgent", "later":
		return "std"
	}
	return "std"
}
