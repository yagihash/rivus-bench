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
    
    final Stream<String> lines = dl.stream;
    final StreamSubscription<String> sub = lines.listen(writeDead);
    written = sub.asFuture<void>();
  }

  void writeDead(String line) {
    
    fs.append('dead', line);
    sinkString('k-dead', line);
  }

  /// Writes the audit row of an event.
  @override
  void audit(Event ev) {
    
    db.insert(Row(ev.topic.length, ev.topic, ev.n, ev.text));
    sinkString('k-audit', '${ev.n}|${ev.text}');
  }

  /// Sends the event of a topic that was over the cap to the dead letters.
  @override
  void reject(String topic) {
    
    rejects++;
    deadLetter(Event('over', 0, topic));
  }

  /// Sends a metric line.
  @override
  void publish(String line) {
    
    net.write(Frame(1, 0, line));
    sinkString('k-metric', line);
  }

  /// Writes an event that nobody took to the file, through its writer, and counts it in the metrics.
  @override
  void deadLetter(Event ev) {
    
    final StreamController<String> ctl = dl;
    ctl.add('${ev.topic}|${ev.text}');
    publish('dead:${ev.topic}');
  }

  /// Writes the last text that was seen, to the summary: the callback of a future.
  void last(String s) {
    
    fs.writeFile('last', s);
    sinkString('k-last', s);
  }

  /// Closes the dead-letter stream and waits for its writer.
  Future<void> finish() async {
    
    dl.close();
    await written;
  }
}
