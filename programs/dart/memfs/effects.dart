// The fake writes of the file system.
import 'fakes/db.dart';
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'model.dart';

/// Keeps nothing: the outs below extend it and write only the lines they keep.
class NopOut implements Out {
  @override
  void ls(String page) {
    
  }

  @override
  void export(String line) {
    
  }

  @override
  void stat(String line) {
    
  }

  @override
  void close(String line) {
    
  }
}

/// The fake writes of the file system: the listing goes over the network, the export and the close line into files, and the stat line into
/// the database.
class Effects implements Out {
  final Conn conn = Conn();
  final FS fs = FS();
  final DB db = DB();

  @override
  void ls(String page) {
    
    conn.write(Frame(1, 0, page));
    sinkString('k-ls', page);
  }

  @override
  void export(String line) {
    
    fs.append('export', line);
    sinkString('k-export', line);
  }

  @override
  void stat(String line) {
    
    db.insert(Row(0, line, 0, ''));
    sinkString('k-stat', line);
  }

  @override
  void close(String line) {
    
    fs.append('close', line);
    sinkString('k-close', line);
  }
}

/// The out of the scratch copy: it keeps its export, and nothing else.
class Scratch extends NopOut {
  final FS fs = FS();

  @override
  void export(String line) {
    
    fs.append('scratch', line);
    sinkString('k-scratch', line);
  }
}
