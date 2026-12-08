// The receiver that stores: a row for each record in the fake database, read back after the write.
import 'fakes/db.dart';
import 'fanout.dart';
import 'types.dart';

class StoreRx implements Receiver {
  final DB db;

  StoreRx(this.db) {
    
  }

  @override
  void take(Rec r) {
    
    db.insert(Row(r.id, r.name, r.qty, r.tag));
    final row = db.scan().last;
    sink('k-row-qty', row.qty);
    sinkString('k-row-note', row.note);
  }
}
