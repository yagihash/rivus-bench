// The event loop's data: an event of the queue, the handler types, where the handlers put what they did, and the state they share.

/// One entry of the queue: the handler it is for, a number and a message.
class Event {
  final String name;
  final int n;
  final String msg;

  Event(this.name, this.n, this.msg) {
    {{probe}}
  }

  /// The text of an event in the log: the interpolation calls it.
  @override
  String toString() {
    {{probe}}
    return 'ev $name $n';
  }
}

/// A handler takes one event; a middleware wraps a handler in another one.
typedef Handler = void Function(Event ev);
typedef Middleware = Handler Function(Handler next);

/// What the entry gives to the handlers: the fake writes.
abstract class Out {
  void putNum(String tag, int n);
  void putText(String tag, String s);
  void logLine(String s);
  void reject(Event ev);
  void miss(Event ev);
}

/// The state that the handlers share.
class Stats {
  int count = 0;
  int total;
  String last;
  final List<int> hist = [];

  Stats(this.total, this.last) {
    {{probe}}
  }
}

/// The tag of an event in the log.
extension EventTag on Event {
  String get tag {
    {{probe}}
    return '$name#$n';
  }
}
