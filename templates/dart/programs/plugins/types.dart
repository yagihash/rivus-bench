// The plugin registry's data: a message, a configuration, and what a plugin and the registry's factories are.

/// What a plugin is sent: a text and a number.
class Msg {
  final String text;
  final int n;

  Msg(this.text, this.n) {
    {{probe}}
  }
}

/// The configuration that a factory gets: a file path and a network address.
class Cfg {
  final String path;
  final String addr;

  Cfg(this.path, this.addr) {
    {{probe}}
  }
}

/// A plugin takes messages; the file, net and db plugins and the decorators are plugins.
abstract class Plugin {
  void send(Msg m);
}

/// A factory builds a plugin from a configuration.
typedef Factory = Plugin Function(Cfg c);

/// Where the plugins put what they send: the entry gives it the fake writes.
abstract class Out {
  void file(String path, String text);
  void net(String addr, String text);
  void db(int n, String text);
  void log(String line);
}
