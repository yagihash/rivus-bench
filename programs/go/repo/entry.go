package main

import (
	"github.com/yagihash/rivus-bench/programs/go/repo/fakes"
	"github.com/yagihash/rivus-bench/programs/go/repo/repo"
)

type world struct {
	tx     *repo.Tx
	users  *repo.Repo[repo.UserID, repo.User]
	orders *repo.Repo[repo.OrderID, repo.Order]
	ocache *repo.Cached[repo.Order]
}

func open(tenant string) *world {
	e := &effects{net: &fakes.Conn{}, fs: &fakes.FS{}}
	w := &world{tx: repo.NewTx(e)}
	w.users = repo.New[repo.UserID, repo.User](&table{db: &fakes.DB{}}, repo.UserCodec{}, w.tx, e, tenant)
	w.orders = repo.New[repo.OrderID, repo.Order](&table{db: &fakes.DB{}}, repo.OrderCodec{}, w.tx, e, tenant)
	w.ocache = repo.Cache(func(k string) (repo.Order, bool) {
		return w.orders.Get(repo.OrderID(k))
	}, e)
	return w
}

func inTx(tenant string, body func(w *world)) {
	w := open(tenant)
	defer w.tx.Commit()
	body(w)
}

func tenant() string {
	return sourceString("s-tenant")
}

func user() repo.User {
	return repo.User{Name: sourceString("s-name"), Email: sourceString("s-email")}
}

func repoUsers() {
	inTx(tenant(), func(w *world) {
		w.users.Create("u1", user())
		w.users.Update("u1", func(u repo.User) repo.User {
			u.Email = "redacted"
			return u
		})
		named := w.users.Find(func(u repo.User) bool {
			return u.Name != ""
		})
		for i := 0; i < len(named); i++ {
			w.users.Create("copy", named[i])
		}
	})
}

func repoOrders() {
	inTx(tenant(), func(w *world) {
		w.orders.Create("o1", repo.Order{Item: sourceString("s-item"), Qty: source("s-qty")})
		w.users.Create("u1", user())
		w.ocache.Get(w.orders.Tenant, "o1")
		if o, ok := w.ocache.Get(w.orders.Tenant, "o1"); ok {
			w.orders.Create("o2", o)
		}
	})
}

func repoMiss() {
	inTx(tenant(), func(w *world) {
		k := sourceString("s-key")
		if o, ok := w.ocache.Get(w.orders.Tenant, k); ok {
			w.users.Create("hit", repo.User{Name: k, Email: o.Item})
		}
	})
}

func repoLedger() {
	lg := repo.NewBook()
	lg.Add(repo.Entry{Note: sourceString("s-lnote"), Tag: sourceString("s-ltag")})
	got := lg.Entries()
	sinkString("k-lnote", got[0].Note)
	sinkString("k-ltag", got[0].Tag)
}

func repoDesk() {
	dk := repo.NewDesk()
	dk.Stamp(sourceString("s-dmark"))
	sinkString("k-dmark", dk.Mark())
	sinkString("k-drest", dk.Rest())
}
