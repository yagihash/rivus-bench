// A repository layer with two instantiations in one unit of work: users and orders, a closure predicate, a cache over the orders, and a
// commit that the unit of work runs in a finally.
import 'effects.dart';
import 'repo.dart';
import 'types.dart';

class World {
  final Tx tx;
  final Repo<UserID, User> users;
  final Repo<OrderID, Order> orders;
  late final Cached<Order> ocache;

  World(this.tx, this.users, this.orders) {
    {{probe}}
    ocache = Cached<Order>(lookup(orders), tx.out);
  }
}

World open(String tenant) {
  {{probe}}
  final e = Effects();
  final tx = Tx(e);
  return World(tx, Repo<UserID, User>(Table(), UserCodec(), tx, e, tenant), Repo<OrderID, Order>(Table(), OrderCodec(), tx, e, tenant));
}

void inTx(String tenant, void Function(World w) body) {
  {{probe}}
  final w = open(tenant);
  try {
    body(w);
  } finally {
    w.tx.commit();
  }
}

String tenant() {
  {{probe}}
  return {{source "s-tenant"}}sourceString('s-tenant');
}

User user() {
  {{probe}}
  return User({{source "s-name"}}sourceString('s-name'), {{source "s-email"}}sourceString('s-email'));
}

/// repoUsers creates a user, overwrites its email, and copies the users with a name.
void repoUsers() {
  {{probe}}
  void body(World w) {
    {{probe}}
    w.users.create(UserID('u1'), user());
    w.users.update(UserID('u1'), redactEmail());
    final found = w.users.find(hasName());
    for (var i = 0; i < found.length; i++) {
      w.users.create(UserID('copy'), found[i]);
    }
  }

  inTx(tenant(), body);
}

/// repoOrders creates an order and a user, and reads the order twice through the cache, the second time from it.
void repoOrders() {
  {{probe}}
  void body(World w) {
    {{probe}}
    w.orders.create(OrderID('o1'), Order({{source "s-item"}}sourceString('s-item'), {{source "s-qty"}}source('s-qty')));
    w.users.create(UserID('u1'), user());
    w.ocache.get(w.orders.tenant, 'o1');
    final o = w.ocache.get(w.orders.tenant, 'o1');
    if (o != null) {
      w.orders.create(OrderID('o2'), o);
    }
  }

  inTx(tenant(), body);
}

/// repoMiss looks up a key that nobody stored, so the found branch is dead.
void repoMiss() {
  {{probe}}
  void body(World w) {
    {{probe}}
    final k = {{source "s-key"}}sourceString('s-key');
    final o = w.ocache.{{layer "cache"}}get(w.orders.tenant, k);
    if (o != null) {
      w.users.create(UserID('hit'), User(k, o.item));
    }
  }

  inTx(tenant(), body);
}

/// repoLedger adds an entry to a Ledger and reads the copy it hands back.
void repoLedger() {
  {{probe}}
  final Ledger lg = Book();
  lg.{{layer "ladd"}}add(Entry({{source "s-lnote"}}sourceString('s-lnote'), {{source "s-ltag"}}sourceString('s-ltag')));
  final got = lg.{{layer "lent"}}entries();
  final first = {{layer "lget"}}got[0];
  {{sink "k-lnote"}}sinkString('k-lnote', {{layer "lnote"}}first.note);
  {{sink "k-ltag"}}sinkString('k-ltag', {{layer "ltag"}}first.tag);
}

/// repoDesk stamps the mark of the first slot of a desk's shelf and reads the mark and the rest back.
void repoDesk() {
  {{probe}}
  final dk = Desk();
  dk.stamp({{source "s-dmark"}}sourceString('s-dmark'));
  {{sink "k-dmark"}}sinkString('k-dmark', dk.markOf());
  {{sink "k-drest"}}sinkString('k-drest', dk.restOf());
}

// the take runs the scenarios through a driver of its own; this makes the committed program a whole one
void main() {}
