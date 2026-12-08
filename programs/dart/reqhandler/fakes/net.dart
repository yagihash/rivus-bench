// The fake network (docs/G15-PLAN.md §2): an ordered inbox of frames that a scenario was given, and an outbox. No socket, no clock, no
// call of a source or a sink.

/// One unit of the wire: a kind, a number and a text.
class Frame {
  final int kind;
  final int n;
  final String text;

  Frame(this.kind, this.n, this.text) {
    {{probe}}
  }
}

/// A fake connection.
class Conn {
  final List<Frame> _in = [];
  final List<Frame> _out = [];
  int _pos = 0;

  /// Puts a frame at the end of the inbox.
  void push(Frame f) {
    {{probe}}
    _in.add(f);
  }

  /// The next frame of the inbox, and a frame of kind -1 when there is none.
  Frame read() {
    {{probe}}
    if (_pos >= _in.length) {
      return Frame(-1, 0, '');
    }
    return _in[_pos++];
  }

  /// Appends a frame to the outbox.
  void write(Frame f) {
    {{probe}}
    _out.add(f);
  }

  /// The outbox in the order of the writes.
  List<Frame> get sent {
    {{probe}}
    return _out;
  }
}
