// The transforms: rename a key, put one config on top of another, fill in a default, read a number.
import 'types.dart';

/// The entries with the key [from] named [to].
List<Entry> rename(List<Entry> es, String from, String to) {
  {{probe}}
  final out = <Entry>[];
  for (final e in es) {
    out.add(e.key == from ? Entry(to, e.value) : e);
  }
  return out;
}

/// The entries of [base] with those of [over] on top: a key that both have gets the value of [over].
List<Entry> merge(List<Entry> base, List<Entry> over) {
  {{probe}}
  final out = [...base];
  for (final o in over) {
    var at = -1;
    for (var i = 0; i < out.length; i++) {
      if (out[i].key == o.key) {
        at = i;
      }
    }
    if (at >= 0) {
      out[at] = o;
    } else {
      out.add(o);
    }
  }
  return out;
}

/// The config of [es], with [key] set to [value] unless it has the key.
Config withDefault(List<Entry> es, String key, String value) {
  {{probe}}
  final c = Config([...es]);
  if (c.find(key) == null) {
    c.entries.add(Entry(key, value));
  }
  return c;
}

/// The port of a config: its `port` number, and 80 when there is none or it is not one.
int port(Config c) {
  {{probe}}
  final v = int.tryParse(c.find('port') ?? '');
  return v == null || v < 0 ? 80 : v;
}

/// An entry of an item table: its value and the note beside it.
class Item {
  final String val;
  final String note;

  Item(this.val, this.note) {
    {{probe}}
  }
}

/// A new table with the items of [base] and then those of [top] over them.
Map<String, Item> overlay(Map<String, Item> base, Map<String, Item> top) {
  {{probe}}
  return {...{{layer "icopy"}}base, ...{{layer "icopyt"}}top};
}

/// Searches the table for a key, one entry after the other; no such key gives an empty item.
Item findItem(Map<String, Item> items, String key) {
  {{probe}}
  for (final e in items.entries) {
    if (e.key == key) {
      return {{layer "ifind"}}e.value;
    }
  }
  return Item('', '');
}
