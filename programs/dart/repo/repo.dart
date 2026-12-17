// A generic repository layer: Repo<K, V> keeps values of any type V in a Store as text, through a Codec<V>, under keys of any Key type K.
// Cached<V> remembers a lookup, and a Tx is a unit of work whose changes are published by commit, which the caller runs in a finally.
import 'types.dart';

class Tx {
  final Out out;
  final List<Rec> log = [];

  Tx(this.out) {
    
  }

  /// Remembers the last data written under a key.
  void track(String key, String data) {
    
    for (var i = 0; i < log.length; i++) {
      if (log[i].key == key) {
        log[i] = Rec(key, data);
        return;
      }
    }
    log.add(Rec(key, data));
  }

  void commit() {
    
    for (var i = 0; i < log.length; i++) {
      final c = log[i];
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
    
    tenant = t;
  }

  String id(K k, String act) {
    
    final K bound = k;
    final String key = bound.text;
    final String t = tenant;
    out.audit('$t $act $key');
    return key;
  }

  void create(K k, V v) {
    
    final key = id(k, 'save');
    final data = codec.enc(v);
    st.put(key, data);
    tx.track(key, data);
  }

  V? get(K k) {
    
    final key = id(k, 'read');
    final rs = st.rows();
    for (var i = 0; i < rs.length; i++) {
      if (rs[i].key == key) {
        return codec.dec(rs[i].data);
      }
    }
    return null;
  }

  List<V> find(Pred<V> pred) {
    
    final found = <V>[];
    final rs = st.rows();
    for (var i = 0; i < rs.length; i++) {
      final v = codec.dec(rs[i].data);
      if (pred(v)) {
        found.add(v);
      }
    }
    return found;
  }

  void update(K k, Rewrite<V> f) {
    
    final v = get(k);
    if (v != null) {
      final nv = f(v);
      create(k, nv);
    }
  }
}

/// The closures that the entry gives to find, update and Cached.
Pred<User> hasName() {
  
  bool named(User u) {
    
    return u.name != '';
  }

  return named;
}

Rewrite<User> redactEmail() {
  
  User redact(User u) {
    
    return User(u.name, 'redacted');
  }

  return redact;
}

Loader<Order> lookup(Repo<OrderID, Order> r) {
  
  Order? fetch(String k) {
    
    return r.get(OrderID(k));
  }

  return fetch;
}

/// Hashes a scope into a cache bucket; every scope gets the fallback bucket.
String bucket(String scope) {
  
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
    
  }

  V? get(String scope, String key) {
    
    final ck = '${bucket(scope)}/$key';
    out.cacheKey(ck);
    if (ckey == ck) {
      return val;
    }
    final v = load(key);
    if (v != null) {
      ckey = ck;
      val = v;
    }
    return v;
  }
}

class Book implements Ledger {
  final List<Entry> items = [];

  Book() {
    
  }

  @override
  void add(Entry e) {
    
    items.add(e);
  }

  @override
  List<Entry> entries() {
    
    return List<Entry>.of(items);
  }
}

class Desk {
  final Shelf shelf = Shelf();

  Desk() {
    
  }

  void stamp(String v) {
    
    shelf.slots[0].mark = v;
  }

  String markOf() {
    
    return shelf.slots[0].mark;
  }

  String restOf() {
    
    return shelf.slots[0].rest;
  }
}
