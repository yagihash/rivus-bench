import 'types.dart';

/// Writes the text of a message to a path.
class FilePlug implements Plugin {
  final Out out;
  String path = '';

  FilePlug(this.out, Cfg c) {
    {{probe}}
    {{layer "pstore"}}path = c.path;
  }

  @override
  void send(Msg m) {
    {{probe}}
    final String f = {{layer "pload"}}path;
    out.{{layer "file"}}file(f, m.text);
  }
}

/// Sends the text of a message to an address.
class NetPlug implements Plugin {
  final Out out;
  String addr = '';

  NetPlug(this.out, Cfg c) {
    {{probe}}
    {{layer "astore"}}addr = c.addr;
  }

  @override
  void send(Msg m) {
    {{probe}}
    final String a = {{layer "aload"}}addr;
    out.{{layer "net"}}net(a, m.text);
  }
}

/// Stores the number of a message.
class DbPlug implements Plugin {
  final Out out;

  DbPlug(this.out) {
    {{probe}}
  }

  @override
  void send(Msg m) {
    {{probe}}
    out.{{layer "db"}}db(m.n, m.text);
  }
}

/// A decorator: it logs each message, text and number, with its tag, and passes it on.
class Logged implements Plugin {
  final Plugin next;
  final Out out;
  String tag = '';

  Logged(this.next, this.out) {
    {{probe}}
  }

  @override
  void send(Msg m) {
    {{probe}}
    final String t = {{layer "tload"}}tag;
    out.{{layer "log"}}log('$t:${m.text}/${m.n}');
    next.{{layer "inner"}}send(m);
  }
}

/// A decorator that replaces the text of a message by its own.
class Stamp implements Plugin {
  final Plugin next;
  final String text;

  Stamp(this.next, this.text) {
    {{probe}}
  }

  @override
  void send(Msg m) {
    {{probe}}
    next.send(Msg(text, m.n));
  }
}
