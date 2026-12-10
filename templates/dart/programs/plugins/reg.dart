import 'effects.dart';
import 'plug.dart';
import 'types.dart';

class Entry {
  final String name;
  final Factory build;

  Entry(this.name, this.build) {
    {{probe}}
  }
}

/// Gives a concrete plugin type P, which the bound allows, to the registry as a plugin.
class Binder<P extends Plugin> {
  Plugin bind(P x) {
    {{probe}}
    return {{layer "bind"}}x;
  }
}

/// The registry holds the factories in a list, in the order they were registered, and the one that an unknown name gets.
class Registry {
  final List<Entry> entries = [];
  late Factory fallback;

  /// Adds a factory under a name.
  void register(String name, Factory f) {
    {{probe}}
    entries.add(Entry(name, f));
  }

  /// Sets the factory that an unknown name gets.
  void setDefault(Factory f) {
    {{probe}}
    fallback = f;
  }

  /// Builds the plugin of a name, or the default one when no factory has that name.
  Plugin open(String name, Cfg c) {
    {{probe}}
    for (final e in entries) {
      if (e.name == name) {
        return e.build{{layer "mk"}}(c);
      }
    }
    return fallback{{layer "dmk"}}(c);
  }
}

/// The factories of the three kinds of plugin and of the default one: each builds its plugin from a configuration.
class Makers {
  final Effects e;

  Makers(this.e) {
    {{probe}}
  }

  Plugin file(Cfg c) {
    {{probe}}
    return Binder<FilePlug>().bind(FilePlug(e, c));
  }

  Plugin net(Cfg c) {
    {{probe}}
    return Binder<NetPlug>().bind(NetPlug(e, c));
  }

  Plugin db(Cfg c) {
    {{probe}}
    return Binder<DbPlug>().bind(DbPlug(e));
  }

  Plugin fallback(Cfg c) {
    {{probe}}
    return FilePlug(e, Cfg('default.log', ''));
  }
}

/// Registers the factories and the default that an unknown name gets.
Registry setup(Effects e) {
  {{probe}}
  final Registry r = Registry();
  final Makers m = Makers(e);
  r.register('file', m.file);
  r.register('net', m.net);
  r.register('db', m.db);
  r.setDefault(m.fallback);
  return r;
}
