import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'types.dart';

/// The fake writes of the loop: it is the [Out] of the handlers.
class Effects implements Out {
  final Conn out;
  final FS fs;
  int rejects = 0;
  int misses = 0;

  Effects(this.out, this.fs) {
    {{probe}}
  }

  /// Writes a number to the outbox and to the sink of its tag.
  @override
  void putNum(String tag, int n) {
    {{probe}}
    out.write(Frame(1, n, tag));
    switch (tag) {
      case 'count':
        {{sink "k-count"}}sink('k-count', n);
      case 'total':
        {{sink "k-total"}}sink('k-total', n);
      case 'prev':
        {{sink "k-prev"}}sink('k-prev', n);
    }
  }

  /// Writes a text to the outbox and to the sink of its tag.
  @override
  void putText(String tag, String s) {
    {{probe}}
    out.write(Frame(2, 0, '$tag:$s'));
    if (tag == 'last') {
      {{sink "k-last"}}sinkString('k-last', s);
    }
  }

  /// Appends a line to the log file.
  @override
  void logLine(String s) {
    {{probe}}
    fs.append('log', s);
    {{sink "k-log"}}sinkString('k-log', s);
  }

  @override
  void reject(Event ev) {
    {{probe}}
    rejects++;
    out.write(Frame(3, ev.n, ''));
  }

  @override
  void miss(Event ev) {
    {{probe}}
    misses++;
    out.write(Frame(4, 0, ev.name));
  }

  /// Writes the summary of the loop, last of all (the entry calls it in a finally).
  void close(Stats st) {
    {{probe}}
    final line = 'n=${st.count} rej=$rejects miss=$misses last=${st.last}';
    fs.append('log', line);
    {{sink "k-sum"}}sinkString('k-sum', line);
  }
}
