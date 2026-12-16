// The types that every layer of memfs shares: the attributes of a node, the request that a client sends, and the out that the layers
// write to.
part 'meta.g.dart';

/// The attributes of a node.
class Meta {
  String owner;
  String group;
  String mode;

  Meta({this.owner = '', this.group = '', this.mode = ''}) {
    {{probe}}
  }

  /// The attribute that is called name, and '-' for a name that is not one. The name is a string constant at the call sites.
  String get(String name) {
    {{probe}}
    switch (name) {
      case 'owner':
        return owner;
      case 'group':
        return group;
      case 'mode':
        return mode;
    }
    return '-';
  }

  /// Sets the attribute that is called name; a name that is not one is ignored.
  void set(String name, String v) {
    {{probe}}
    switch (name) {
      case 'owner':
        owner = v;
      case 'group':
        group = v;
      case 'mode':
        mode = v;
    }
  }
}

/// Hides a value: whatever it is given, it answers the same text.
String redact(String s) {
  {{probe}}
  return '***';
}

/// What a client sends: the name of a new file and the name of a second one, the text of the first, its owner, group and mode, the
/// target of a link, and a hint that a scenario writes somewhere of its own.
class Req {
  String name;
  String other;
  String body;
  String owner;
  String group;
  String mode;
  String target;
  String hint;

  Req({this.name = '', this.other = '', this.body = '', this.owner = '', this.group = '', this.mode = '', this.target = '', this.hint = ''}) {
    {{probe}}
  }
}

/// Where the layers write to: the listing, the export, the stat line and the close line.
abstract interface class Out {
  void ls(String page);
  void export(String line);
  void stat(String line);
  void close(String line);
}
