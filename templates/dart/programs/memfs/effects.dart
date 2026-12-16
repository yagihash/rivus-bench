// The fake writes of the file system.
import 'fakes/db.dart';
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'model.dart';

/// Keeps nothing: the outs below extend it and write only the lines they keep.
class NopOut implements Out {
  @override
  void ls(String page) {
    {{probe}}
  }

  @override
  void export(String line) {
    {{probe}}
  }

  @override
  void stat(String line) {
    {{probe}}
  }

  @override
  void close(String line) {
    {{probe}}
  }

  @override
  void du(String line) {
    {{probe}}
  }

  @override
  void snap(String line) {
    {{probe}}
  }

  @override
  void mounts(String line) {
    {{probe}}
  }

  @override
  void journal(String line) {
    {{probe}}
  }

  @override
  void err(String text) {
    {{probe}}
  }

  @override
  void feed(String line) {
    {{probe}}
  }

  @override
  void audit(String line) {
    {{probe}}
  }

  @override
  void quota(String line) {
    {{probe}}
  }

  @override
  void manifest(String line) {
    {{probe}}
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
    {{probe}}
    conn.write(Frame(1, 0, page));
    {{sink "k-ls"}}sinkString('k-ls', page);
  }

  @override
  void export(String line) {
    {{probe}}
    fs.append('export', line);
    {{sink "k-export"}}sinkString('k-export', line);
  }

  @override
  void stat(String line) {
    {{probe}}
    db.insert(Row(0, line, 0, ''));
    {{sink "k-stat"}}sinkString('k-stat', line);
  }

  @override
  void close(String line) {
    {{probe}}
    fs.append('close', line);
    {{sink "k-close"}}sinkString('k-close', line);
  }

  @override
  void du(String line) {
    {{probe}}
    db.insert(Row(0, line, 0, ''));
    {{sink "k-du"}}sinkString('k-du', line);
  }

  @override
  void snap(String line) {
    {{probe}}
    fs.append('snap', line);
    {{sink "k-snap"}}sinkString('k-snap', line);
  }

  @override
  void mounts(String line) {
    {{probe}}
    conn.write(Frame(2, 0, line));
    {{sink "k-mounts"}}sinkString('k-mounts', line);
  }

  @override
  void journal(String line) {
    {{probe}}
    fs.append('journal', line);
    {{sink "k-journal"}}sinkString('k-journal', line);
  }

  @override
  void err(String text) {
    {{probe}}
    fs.append('errors', text);
    {{sink "k-err"}}sinkString('k-err', text);
  }

  @override
  void feed(String line) {
    {{probe}}
    conn.write(Frame(3, 0, line));
    {{sink "k-feed"}}sinkString('k-feed', line);
  }

  @override
  void audit(String line) {
    {{probe}}
    fs.append('audit', line);
    {{sink "k-audit"}}sinkString('k-audit', line);
  }

  @override
  void quota(String line) {
    {{probe}}
    db.insert(Row(0, line, 0, ''));
    {{sink "k-quota"}}sinkString('k-quota', line);
  }

  @override
  void manifest(String line) {
    {{probe}}
    fs.append('manifest', line);
    {{sink "k-manifest"}}sinkString('k-manifest', line);
  }
}

/// The out of the scratch copy: it keeps its export, and nothing else.
class Scratch extends NopOut {
  final FS fs = FS();

  @override
  void export(String line) {
    {{probe}}
    fs.append('scratch', line);
    {{sink "k-scratch"}}sinkString('k-scratch', line);
  }
}
