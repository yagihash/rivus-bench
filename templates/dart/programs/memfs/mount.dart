// The mount table: file systems that are found by the prefix they are mounted at. A file system holds a directory, and a value that is set
// through the table sits six levels down: the table, a mount, its file system, the directory, a node, its attributes and the extended
// attribute.
import 'model.dart';
import 'node.dart' as node;
import 'tree.dart';

/// A file system: its root directory.
class FS {
  final Dir root;

  FS(this.root) {
    {{probe}}
  }

  /// Makes a file in the root.
  void create(String name, Meta meta) {
    {{probe}}
    root.add(name, node.newFile(name, '', meta));
  }
}

/// Makes a file system with an empty root.
FS newFS() {
  {{probe}}
  return FS(newDir('/'));
}

/// A file system and the prefix it is mounted at.
class Mount {
  final String prefix;
  final FS fs;

  Mount(this.prefix, this.fs) {
    {{probe}}
  }
}

/// The mounts in the order they were added.
class Table {
  final List<Mount> mounts = [];

  /// Adds a file system at a prefix.
  void mount(String prefix, FS f) {
    {{probe}}
    mounts.add(Mount(prefix, f));
  }

  /// The first mount with the prefix, and null when there is none.
  Mount? find(String prefix) {
    {{probe}}
    final List<Mount> all = mounts;
    final i = all.indexWhere((m) => m.prefix == prefix);
    return i < 0 ? null : all[i];
  }

  /// Sets the extended attribute of the node called name in the file system mounted at the prefix.
  void setX(String prefix, String name, String key, String v) {
    {{probe}}
    final m = {{layer "mfs"}}find(prefix);
    m!.fs.root.open(name)!.meta().setX(key, v);
  }

  /// Writes the extended attribute of the node called name in the file system mounted at the prefix.
  void report(Out out, String prefix, String name, String key) {
    {{probe}}
    final m = {{layer "mfr"}}find(prefix);
    out.{{layer "mro"}}mounts(prefix + '=' + (m!.fs.root.open(name)!.meta().xattr[key] ?? ''));
  }
}
