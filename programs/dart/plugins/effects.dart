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
    
  }

  /// Writes a line to a file.
  @override
  void file(String path, String text) {
    
    fs.append(path, text);
    sinkString('k-file', '$path|$text');
  }

  /// Sends a frame to an address.
  @override
  void net(String addr, String text) {
    
    net_.write(Frame(1, 0, '$addr $text'));
    sinkString('k-net', '$addr $text');
  }

  /// Inserts a row; only its number is a sink.
  @override
  void db(int n, String text) {
    
    db_.insert(Row(1, '', n, text));
    sink('k-db', n);
  }

  /// Writes a log line.
  @override
  void log(String line) {
    
    fs.append('log', line);
    sinkString('k-log', line);
  }
}
