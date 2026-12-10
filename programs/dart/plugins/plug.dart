import 'types.dart';

/// Writes the text of a message to a path.
class FilePlug implements Plugin {
  final Out out;
  String path = '';

  FilePlug(this.out, Cfg c) {
    
    path = c.path;
  }

  @override
  void send(Msg m) {
    
    final String f = path;
    out.file(f, m.text);
  }
}

/// Sends the text of a message to an address.
class NetPlug implements Plugin {
  final Out out;
  String addr = '';

  NetPlug(this.out, Cfg c) {
    
    addr = c.addr;
  }

  @override
  void send(Msg m) {
    
    final String a = addr;
    out.net(a, m.text);
  }
}

/// Stores the number of a message.
class DbPlug implements Plugin {
  final Out out;

  DbPlug(this.out) {
    
  }

  @override
  void send(Msg m) {
    
    out.db(m.n, m.text);
  }
}

/// A decorator: it logs each message, text and number, with its tag, and passes it on.
class Logged implements Plugin {
  final Plugin next;
  final Out out;
  String tag = '';

  Logged(this.next, this.out) {
    
  }

  @override
  void send(Msg m) {
    
    final String t = tag;
    out.log('$t:${m.text}/${m.n}');
    next.send(m);
  }
}

/// A decorator that replaces the text of a message by its own.
class Stamp implements Plugin {
  final Plugin next;
  final String text;

  Stamp(this.next, this.text) {
    
  }

  @override
  void send(Msg m) {
    
    next.send(Msg(text, m.n));
  }
}
