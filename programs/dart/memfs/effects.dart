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

  @override
  void du(String line) {
    
  }

  @override
  void snap(String line) {
    
  }

  @override
  void mounts(String line) {
    
  }

  @override
  void journal(String line) {
    
  }

  @override
  void err(String text) {
    
  }

  @override
  void feed(String line) {
    
  }

  @override
  void audit(String line) {
    
  }

  @override
  void quota(String line) {
    
  }

  @override
  void manifest(String line) {
    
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

  @override
  void du(String line) {
    
    db.insert(Row(0, line, 0, ''));
    sinkString('k-du', line);
  }

  @override
  void snap(String line) {
    
    fs.append('snap', line);
    sinkString('k-snap', line);
  }

  @override
  void mounts(String line) {
    
    conn.write(Frame(2, 0, line));
    sinkString('k-mounts', line);
  }

  @override
  void journal(String line) {
    
    fs.append('journal', line);
    sinkString('k-journal', line);
  }

  @override
  void err(String text) {
    
    fs.append('errors', text);
    sinkString('k-err', text);
  }

  @override
  void feed(String line) {
    
    conn.write(Frame(3, 0, line));
    sinkString('k-feed', line);
  }

  @override
  void audit(String line) {
    
    fs.append('audit', line);
    sinkString('k-audit', line);
  }

  @override
  void quota(String line) {
    
    db.insert(Row(0, line, 0, ''));
    sinkString('k-quota', line);
  }

  @override
  void manifest(String line) {
    
    fs.append('manifest', line);
    sinkString('k-manifest', line);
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
