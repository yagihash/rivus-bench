// A plugin registry of the programs: a name picks a factory, the plugin it builds is called through its interface, a decorator wraps
// it, and an unknown name gets the default plugin.
import 'effects.dart';
import 'plug.dart';
import 'reg.dart';
import 'types.dart';

/// Builds the plugin of a name and wraps it in the logging decorator, which tags its lines with the name.
Plugin open(Effects e, Registry r, String name, Cfg c) {
  {{probe}}
  final Plugin inner = r.{{layer "open"}}open(name, c);
  final Logged l = Logged(inner, e);
  {{layer "tstore"}}l.tag = name;
  return l;
}

Cfg cfg() {
  {{probe}}
  return Cfg({{source "s-path"}}sourceString('s-path'), {{source "s-addr"}}sourceString('s-addr'));
}

Msg payload() {
  {{probe}}
  return Msg({{source "s-data"}}sourceString('s-data'), {{source "s-n"}}source('s-n'));
}

/// Gives a message to a plugin.
void send(Plugin pl, Msg m) {
  {{probe}}
  pl.{{layer "send"}}send(m);
}

/// plugFile opens the file plugin with the configuration, and the db plugin, and sends the payload to both.
void plugFile() {
  {{probe}}
  final Effects e = Effects();
  final Registry r = setup(e);
  send(open(e, r, 'file', cfg()), payload());
  send(open(e, r, 'db', Cfg('', '')), payload());
}

/// plugTwo builds two file plugins, only the second of which is sent to, and a net plugin that gets the configuration.
void plugTwo() {
  {{probe}}
  final Effects e = Effects();
  final Registry r = setup(e);
  open(e, r, 'file', cfg());
  send(open(e, r, 'file', Cfg('out.txt', '')), payload());
  send(open(e, r, 'net', cfg()), payload());
}

/// plugDefault opens a name that nobody registered, so the default plugin is used, and stamps it; the net and db plugins get the payload.
void plugDefault() {
  {{probe}}
  final Effects e = Effects();
  final Registry r = setup(e);
  final Plugin u = open(e, r, {{source "s-name"}}sourceString('s-name'), Cfg('', ''));
  send(Stamp(u, 'hidden'), payload());
  send(open(e, r, 'net', Cfg('', '10.0.0.9')), payload());
  send(open(e, r, 'db', Cfg('', '')), payload());
}

// the take runs the scenarios through a driver of its own; this makes the committed program a whole one
void main() {}
