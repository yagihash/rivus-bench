// A generic repository layer: Repo<K, V> keeps values of any type V in a Store as text, through a Codec<V>, under keys of any Key type K.
// Cached<V> remembers a lookup, and a Tx is a unit of work whose changes are published by commit, which the caller runs in a finally.
import 'types.dart';

class Tx {
  final Out out;
  final List<Rec> log = [];

  Tx(this.out) {
    {{probe}}
  }

  /// Remembers the last data written under a key.
  void track(String key, String data) {
    {{probe}}
    for (var i = 0; i < log.length; i++) {
      if (log[i].key == key) {
        log[i] = {{layer "tover"}}Rec(key, data);
        return;
      }
    }
    log.add({{layer "tadd"}}Rec(key, data));
  }

  void commit() {
    {{probe}}
    for (var i = 0; i < log.length; i++) {
      final c = {{layer "tget"}}log[i];
      out.publish(c.key, c.data);
    }
  }
}

class Repo<K extends Key, V> {
  final Store st;
  final Codec<V> codec;
  final Tx tx;
  final Out out;
  String tenant = '';

  Repo(this.st, this.codec, this.tx, this.out, String t) {
    {{probe}}
    {{layer "tset"}}tenant = t;
  }

  String id(K k, String act) {
    {{probe}}
    final K bound = {{layer "gk"}}k;
    final String key = bound.text;
    final String t = {{layer "tload"}}tenant;
    out.audit('$t $act $key');
    return key;
  }

  void create(K k, V v) {
    {{probe}}
    final key = id(k, 'save');
    final data = codec.{{layer "enc"}}enc(v);
    st.{{layer "put"}}put(key, data);
    tx.track(key, data);
  }

  V? get(K k) {
    {{probe}}
    final key = id(k, 'read');
    final rs = st.{{layer "rows"}}rows();
    for (var i = 0; i < rs.length; i++) {
      if (rs[i].key == key) {
        return codec.{{layer "dec"}}dec(rs[i].data);
      }
    }
    return null;
  }

  List<V> find(Pred<V> pred) {
    {{probe}}
    final found = <V>[];
    final rs = st.rows();
    for (var i = 0; i < rs.length; i++) {
      final v = codec.dec(rs[i].data);
      if (pred{{layer "pred"}}(v)) {
        found.add(v);
      }
    }
    return found;
  }

  void update(K k, Rewrite<V> f) {
    {{probe}}
    final v = get(k);
    if (v != null) {
      final nv = f{{layer "upd"}}(v);
      create(k, nv);
    }
  }
}

/// The closures that the entry gives to find, update and Cached.
Pred<User> hasName() {
  {{probe}}
  bool named(User u) {
    {{probe}}
    return u.name != '';
  }

  return named;
}

Rewrite<User> redactEmail() {
  {{probe}}
  User redact(User u) {
    {{probe}}
    return User(u.name, 'redacted');
  }

  return redact;
}

Loader<Order> lookup(Repo<OrderID, Order> r) {
  {{probe}}
  Order? fetch(String k) {
    {{probe}}
    return r.get(OrderID(k));
  }

  return fetch;
}

/// Hashes a scope into a cache bucket; every scope gets the fallback bucket.
String bucket(String scope) {
  {{probe}}
  if (scope.isEmpty) {
    return 'b0';
  }
  return 'b0';
}

class Cached<V> {
  final Loader<V> load;
  final Out out;
  String ckey = '';
  V? val;

  Cached(this.load, this.out) {
    {{probe}}
  }

  V? get(String scope, String key) {
    {{probe}}
    final ck = '${bucket(scope)}/$key';
    out.cacheKey(ck);
    if (ckey == ck) {
      return {{layer "cget"}}val;
    }
    final v = load{{layer "load"}}(key);
    if (v != null) {
      ckey = ck;
      {{layer "cset"}}val = v;
    }
    return v;
  }
}

class Book implements Ledger {
  final List<Entry> items = [];

  Book() {
    {{probe}}
  }

  @override
  void add(Entry e) {
    {{probe}}
    items.add({{layer "lput"}}e);
  }

  @override
  List<Entry> entries() {
    {{probe}}
    return {{layer "lcopy"}}List<Entry>.of(items);
  }
}

class Desk {
  final Shelf shelf = Shelf();

  Desk() {
    {{probe}}
  }

  void stamp(String v) {
    {{probe}}
    {{layer "dset"}}shelf.slots[0].mark = v;
  }

  String markOf() {
    {{probe}}
    return {{layer "dget"}}shelf.slots[0].mark;
  }

  String restOf() {
    {{probe}}
    return shelf.slots[0].rest;
  }
}
