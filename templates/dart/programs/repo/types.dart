// The repository's data: two entities with their key types, the codecs that turn them into text, and the interfaces of what they sit on.

typedef Pred<V> = bool Function(V v);
typedef Rewrite<V> = V Function(V v);
typedef Loader<V> = V? Function(String key);

/// A key type: the text of the key.
abstract class Key {
  String get text;
}

class UserID implements Key {
  @override
  final String text;

  UserID(this.text) {
    {{probe}}
  }
}

class OrderID implements Key {
  @override
  final String text;

  OrderID(this.text) {
    {{probe}}
  }
}

class User {
  final String name;
  final String email;

  User(this.name, this.email) {
    {{probe}}
  }
}

class Order {
  final String item;
  final int qty;

  Order(this.item, this.qty) {
    {{probe}}
  }
}

/// What a store keeps: a key and the encoded text.
class Rec {
  final String key;
  final String data;

  Rec(this.key, this.data) {
    {{probe}}
  }
}

abstract class Store {
  void put(String key, String data);
  List<Rec> rows();
}

abstract class Codec<V> {
  String enc(V v);
  V dec(String s);
}

/// Where commits, audit lines and cache keys go: the entry gives it the fake writes.
abstract class Out {
  void publish(String key, String data);
  void audit(String line);
  void cacheKey(String key);
}

class UserCodec implements Codec<User> {
  @override
  String enc(User u) {
    {{probe}}
    return '${u.name}|${u.email}';
  }

  @override
  User dec(String s) {
    {{probe}}
    final i = s.indexOf('|');
    return User(s.substring(0, i), s.substring(i + 1));
  }
}

class OrderCodec implements Codec<Order> {
  @override
  String enc(Order o) {
    {{probe}}
    return '${o.item}|${o.qty}';
  }

  @override
  Order dec(String s) {
    {{probe}}
    final i = s.indexOf('|');
    return Order(s.substring(0, i), int.parse(s.substring(i + 1)));
  }
}

/// A line of a Ledger: a note and the tag it is filed under.
class Entry {
  final String note;
  final String tag;

  Entry(this.note, this.tag) {
    {{probe}}
  }
}

/// A list of entries behind an interface: add appends one, entries hands the list back as a copy.
abstract class Ledger {
  void add(Entry e);
  List<Entry> entries();
}

/// A Slot is one element of a Shelf: a mark and the rest.
class Slot {
  String mark = '';
  String rest = '';

  Slot() {
    {{probe}}
  }
}

/// A Shelf keeps its slots in a list, and a Desk keeps a Shelf: a mark is three fields deep (desk.shelf.slots[0].mark).
class Shelf {
  final List<Slot> slots = [];

  Shelf() {
    {{probe}}
    slots.add(Slot());
  }
}
