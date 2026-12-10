import 'fakes/db.dart';
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'types.dart';

/// The fake writes of the program: file, network and database, and the log.
class Effects implements Out {
  final DB db_ = DB();
  final Conn net_ = Conn();
  final FS fs = FS();

  Effects() {
    {{probe}}
  }

  /// Writes a line to a file.
  @override
  void file(String path, String text) {
    {{probe}}
    fs.append(path, text);
    {{sink "k-file"}}sinkString('k-file', '$path|$text');
  }

  /// Sends a frame to an address.
  @override
  void net(String addr, String text) {
    {{probe}}
    net_.write(Frame(1, 0, '$addr $text'));
    {{sink "k-net"}}sinkString('k-net', '$addr $text');
  }

  /// Inserts a row; only its number is a sink.
  @override
  void db(int n, String text) {
    {{probe}}
    db_.insert(Row(1, '', n, text));
    {{sink "k-db"}}sink('k-db', n);
  }

  /// Writes a log line.
  @override
  void log(String line) {
    {{probe}}
    fs.append('log', line);
    {{sink "k-log"}}sinkString('k-log', line);
  }
}
