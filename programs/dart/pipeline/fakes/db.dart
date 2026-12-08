// The fake database: rows in insertion order, found by linear search.

/// A row: an int key and fields.
class Row {
  final int key;
  final String name;
  final int qty;
  final String note;

  Row(this.key, this.name, this.qty, this.note) {
    {{probe}}
  }

  /// A copy of the row with another quantity.
  Row withQty(int q) {
    {{probe}}
    return Row(key, name, q, note);
  }
}

/// The fake database.
class DB {
  final List<Row> _rows = [];

  /// Adds a row at the end.
  void insert(Row r) {
    {{probe}}
    _rows.add(r);
  }

  /// The first row with the key, or null.
  Row? get(int key) {
    {{probe}}
    for (final r in _rows) {
      if (r.key == key) {
        return r;
      }
    }
    return null;
  }

  /// Replaces the first row with the same key and says whether there was one.
  bool update(Row r) {
    {{probe}}
    for (var i = 0; i < _rows.length; i++) {
      if (_rows[i].key == r.key) {
        _rows[i] = r;
        return true;
      }
    }
    return false;
  }

  /// The rows in insertion order.
  List<Row> scan() {
    {{probe}}
    return _rows;
  }
}
