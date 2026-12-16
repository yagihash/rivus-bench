// The types that every layer of memfs shares: the attributes of a node, the request that a client sends, and the out that the layers
// write to.
part 'meta.g.dart';

/// The attributes of a node.
class Meta {
  String owner;
  String group;
  String mode;
  final Map<String, String> xattr;

  Meta({this.owner = '', this.group = '', this.mode = '', Map<String, String>? xattr}) : xattr = xattr ?? {} {
    {{probe}}
  }

  /// A shallow copy: it holds the same map of extended attributes.
  Meta copy() {
    {{probe}}
    return Meta(owner: owner, group: group, mode: mode, xattr: xattr);
  }

  /// Sets the extended attribute that is called key.
  void setX(String key, String v) {
    {{probe}}
    xattr[key] = v;
  }

  /// The names of the extended attributes in sorted order.
  List<String> keys() {
    {{probe}}
    final ks = xattr.keys.toList();
    ks.sort();
    return ks;
  }

  /// Writes a value over the value of every extended attribute.
  void fillX(String v) {
    {{probe}}
    xattr.forEach((k, old) {
      {{probe}}
      xattr[k] = v;
    });
  }

  /// The values of the extended attributes in the order of the keys, as one page; the keys are not in it.
  String xPage() {
    {{probe}}
    var page = '';
    for (final k in keys()) {
      page += xattr[k]! + ';';
    }
    return page;
  }

  /// The attribute that is called name, and '-' for a name that is not one. The name is a string constant at most call sites; fsMiss gives the client's.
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
/// target of a link, a hint that a scenario writes somewhere of its own, the key and the value of an extended attribute, the user and the
/// working directory of a session, the names of two attributes that a client asks about, the new name of a rename, the flags and the
/// offset of an open, a mount point, the label of an audit, the limit of a quota and the label of a manifest.
class Req {
  String name;
  String other;
  String body;
  String owner;
  String group;
  String mode;
  String target;
  String hint;
  String xkey;
  String xval;
  String user;
  String cwd;
  String attr;
  String attr2;
  String newName;
  int flags;
  int off;
  String mpoint;
  String label;
  String quota;
  String slabel;

  Req({this.name = '', this.other = '', this.body = '', this.owner = '', this.group = '', this.mode = '', this.target = '', this.hint = '', this.xkey = '', this.xval = '', this.user = '', this.cwd = '', this.attr = '', this.attr2 = '', this.newName = '', this.flags = 0, this.off = 0, this.mpoint = '', this.label = '', this.quota = '', this.slabel = ''}) {
    {{probe}}
  }
}

/// Where the layers write to: the listing, the export, the stat line, the close line, the usage line of a scan, the snapshot report, the
/// line of a mount and the replayed journal, the error text, the feed's echo, and the audit, quota and manifest lines of a walk.
abstract interface class Out {
  void ls(String page);
  void export(String line);
  void stat(String line);
  void close(String line);
  void du(String line);
  void snap(String line);
  void mounts(String line);
  void journal(String line);
  void err(String text);
  void feed(String line);
  void audit(String line);
  void quota(String line);
  void manifest(String line);
}
