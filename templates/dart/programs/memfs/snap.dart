// The snapshot of a file: a copy of its text and a shallow copy of its attributes, which keeps the map of the extended attributes that the
// file has. A write to the file after the snapshot does not change the text of the snapshot.
import 'model.dart';
import 'node.dart' show Node;

/// The attributes that the snapshot holds.
class Inode {
  Meta meta;

  Inode(this.meta) {
    {{probe}}
  }
}

/// The file of the snapshot.
class File {
  final Inode inode;

  File(this.inode) {
    {{probe}}
  }
}

/// A snapshot: the text at the time and the file.
class Snap {
  final String body;
  final File file;

  Snap(this.body, this.file) {
    {{probe}}
  }

  /// Replaces the attributes of the snapshot by a shallow write of a value.
  void set(Meta meta) {
    {{probe}}
    file.inode.meta = meta;
  }

  /// Writes the text of the snapshot and the extended attribute that is called key.
  void report(Out out, String key) {
    {{probe}}
    out.{{layer "snw"}}snap(body);
    out.{{layer "snx"}}snap(file.inode.meta.xattr[key] ?? '');
  }
}

/// Makes a snapshot of a node.
Snap take(Node n) {
  {{probe}}
  return Snap(n.{{layer "snb"}}read(), File(Inode(n.{{layer "snm"}}meta().copy())));
}
