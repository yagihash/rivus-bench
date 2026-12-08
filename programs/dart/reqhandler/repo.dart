import 'fakes/db.dart';
import 'types.dart';

/// The repository over the fake database. [saved] is called after every row that was written.
class Repo {
  final DB db;
  final void Function() saved;

  Repo(this.db, this.saved) {
    
  }

  /// The row with the id as its key.
  Row? find(int id) {
    
    for (final row in db.scan()) {
      if (row.key == id) {
        return row;
      }
    }
    return null;
  }

  /// Inserts a new row for the item.
  void add(int id, Item it) {
    
    final row = Row(id, it.name, it.qty, it.note);
    db.insert(row);
    saved();
  }

  /// Adds the quantity of the item to the row and returns the new total.
  int update(Row old, Item it) {
    
    final row = old.withQty(old.qty + it.qty);
    db.update(row);
    saved();
    return row.qty;
  }
}
