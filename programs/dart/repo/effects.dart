import 'fakes/db.dart' as fk;
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'types.dart';

/// The store of one repository: the rows are in the fake database and in a list that find and get read.
class Table implements Store {
  final fk.DB db_ = fk.DB();
  final List<Rec> recs = [];

  @override
  void put(String key, String data) {
    
    db_.insert(fk.Row(recs.length, key, 0, data));
    sinkString('k-row', '$key|$data');
    for (var i = 0; i < recs.length; i++) {
      if (recs[i].key == key) {
        recs[i] = Rec(key, data);
        return;
      }
    }
    recs.add(Rec(key, data));
  }

  @override
  List<Rec> rows() {
    
    return recs;
  }
}

/// The fake writes of the program: the published changes (network) and the audit lines (file).
class Effects implements Out {
  final Conn net_ = Conn();
  final FS fs = FS();

  @override
  void publish(String key, String data) {
    
    net_.write(Frame(1, 0, '$key $data'));
    sinkString('k-pub', '$key $data');
  }

  @override
  void audit(String line) {
    
    fs.append('audit', line);
    sinkString('k-audit', line);
  }

  @override
  void cacheKey(String key) {
    
    sinkString('k-ckey', key);
  }
}
