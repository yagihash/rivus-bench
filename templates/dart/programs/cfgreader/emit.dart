// The writers: the config goes to a file and to the network, and the problems to an error file.
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'transform.dart';
import 'types.dart';

/// Writes the config to `out.cfg`, tells the network its port, mode, summary and revision, and appends the problems to `errors`.
void emit(FS fs, Conn net, Config cfg, int rev, List<Problem> ps) {
  {{probe}}
  final b = StringBuffer();
  for (final e in cfg.entries) {
    b.writeln('$e');
  }
  final text = b.toString();
  fs.writeFile('out.cfg', text);
  {{sink "k-file"}}sinkString('k-file', text);
  final p = port(cfg);
  net.write(Frame(1, p, ''));
  {{sink "k-port"}}sink('k-port', p);
  final mode = cfg.find('mode') ?? '';
  net.write(Frame(2, 0, mode));
  {{sink "k-mode"}}sinkString('k-mode', mode);
  final sum = cfg.summary;
  net.write(Frame(3, 0, sum));
  {{sink "k-sum"}}sinkString('k-sum', sum);
  net.write(Frame(4, rev, ''));
  {{sink "k-rev"}}sink('k-rev', rev);
  for (final pr in ps) {
    final line = '$pr';
    fs.append('errors', line);
    {{sink "k-err"}}sinkString('k-err', line);
  }
}

/// Writes the value of two items to the network and the note of the first to a file.
void emitItems(FS fs, Conn net, Item a, Item b) {
  {{probe}}
  net.write(Frame(5, 0, a.val));
  {{sink "k-ia"}}sinkString('k-ia', a.val);
  net.write(Frame(6, 0, b.val));
  {{sink "k-ib"}}sinkString('k-ib', b.val);
  fs.writeFile('items.cfg', a.note);
  {{sink "k-ianote"}}sinkString('k-ianote', a.note);
}
