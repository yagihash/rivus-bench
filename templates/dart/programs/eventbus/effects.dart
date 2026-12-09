import 'dart:async';

import 'fakes/db.dart';
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'types.dart';

/// The fake writes of the program. The dead-letter file has one writer, the listener of a stream: a line is added to the stream, the
/// listener writes it, and [finish] waits for the end of the stream.
class Effects implements Out {
  final DB db = DB();
  final Conn net = Conn();
  final FS fs = FS();
  final StreamController<String> dl = StreamController<String>(sync: true);
  late final Future<void> written;
  int rejects = 0;

  Effects() {
    {{probe}}
    final Stream<String> lines = dl.stream;
    final StreamSubscription<String> sub = lines.{{layer "drecv"}}listen(writeDead);
    written = sub.asFuture<void>();
  }

  void writeDead(String line) {
    {{probe}}
    fs.append('dead', line);
    {{sink "k-dead"}}sinkString('k-dead', line);
  }

  /// Writes the audit row of an event.
  @override
  void audit(Event ev) {
    {{probe}}
    db.insert(Row(ev.topic.length, ev.topic, ev.n, ev.text));
    {{sink "k-audit"}}sinkString('k-audit', '${ev.n}|${ev.text}');
  }

  /// Sends the event of a topic that was over the cap to the dead letters.
  @override
  void reject(String topic) {
    {{probe}}
    rejects++;
    {{layer "rdead"}}deadLetter(Event('over', 0, topic));
  }

  /// Sends a metric line.
  @override
  void publish(String line) {
    {{probe}}
    net.write(Frame(1, 0, line));
    {{sink "k-metric"}}sinkString('k-metric', line);
  }

  /// Writes an event that nobody took to the file, through its writer, and counts it in the metrics.
  @override
  void deadLetter(Event ev) {
    {{probe}}
    final StreamController<String> ctl = dl;
    ctl.{{layer "dsend"}}add('${ev.topic}|${ev.text}');
    {{layer "dpub"}}publish('dead:${ev.topic}');
  }

  /// Writes the last text that was seen, to the summary: the callback of a future.
  void last(String s) {
    {{probe}}
    fs.writeFile('last', s);
    {{sink "k-last"}}sinkString('k-last', s);
  }

  /// Closes the dead-letter stream and waits for its writer.
  Future<void> finish() async {
    {{probe}}
    dl.close();
    await written;
  }
}
