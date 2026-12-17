import 'fakes/db.dart';
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'types.dart';

/// The fake writes of the program: the access and error logs (files), the metrics (database) and the response (network).
class Effects implements Out {
  final DB db_ = DB();
  final Conn net_ = Conn();
  final FS fs = FS();

  Effects() {
    {{probe}}
  }

  @override
  void log(String line) {
    {{probe}}
    fs.append('access', line);
    {{sink "k-log"}}sinkString('k-log', line);
  }

  @override
  void metric(int n) {
    {{probe}}
    db_.insert(Row(1, '', n, ''));
    {{sink "k-met"}}sink('k-met', n);
  }

  @override
  void err(String text) {
    {{probe}}
    fs.append('errors', text);
    {{sink "k-err"}}sinkString('k-err', text);
  }

  /// Writes the response to the client.
  void respond(Resp r) {
    {{probe}}
    net_.write(Frame(r.status, 0, r.text));
    {{sink "k-resp"}}sinkString('k-resp', '${r.status} ${r.text}');
  }

  /// Reports what a table handler wrote.
  void tab(String text) {
    {{probe}}
    fs.append('table', text);
    {{sink "k-tab"}}sinkString('k-tab', text);
  }
}
