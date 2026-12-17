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
    
  }

  @override
  void log(String line) {
    
    fs.append('access', line);
    sinkString('k-log', line);
  }

  @override
  void metric(int n) {
    
    db_.insert(Row(1, '', n, ''));
    sink('k-met', n);
  }

  @override
  void err(String text) {
    
    fs.append('errors', text);
    sinkString('k-err', text);
  }

  /// Writes the response to the client.
  void respond(Resp r) {
    
    net_.write(Frame(r.status, 0, r.text));
    sinkString('k-resp', '${r.status} ${r.text}');
  }

  /// Reports what a table handler wrote.
  void tab(String text) {
    
    fs.append('table', text);
    sinkString('k-tab', text);
  }
}
