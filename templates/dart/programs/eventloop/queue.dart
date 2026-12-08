import 'fakes/net.dart';
import 'types.dart';

/// The name of the handler for each kind of frame.
const names = ['', 'add', 'note', 'reset', 'ping'];

/// Reads events from the fake connection, in order.
class Queue {
  final Conn conn;

  Queue(this.conn) {
    {{probe}}
  }

  /// The next event, and null at the end of the queue or at a frame of an unknown kind. The loop awaits this one pending future.
  Future<Event?> next() async {
    {{probe}}
    final f = conn.read();
    if (f.kind < 1 || f.kind >= names.length) {
      return null;
    }
    return Event(names[f.kind], f.n, f.text);
  }
}
