// An open file: a handle holds an open file, which holds the inode that it reads and writes through. The owner of the node is four field
// hops from the handle.
import 'model.dart';
import 'node.dart';

/// The switches of a handle: trace makes close write the group too.
class Options {
  final bool trace;

  Options({this.trace = false}) {
    {{probe}}
  }
}

/// What an open file stands for: the node and its attributes, which are the node's own.
class Inode {
  final Meta meta;
  final Node node;

  Inode(this.meta, this.node) {
    {{probe}}
  }
}

/// The open file of a handle.
class OpenFile {
  final Inode inode;

  OpenFile(this.inode) {
    {{probe}}
  }
}

/// What open gives back.
class Handle {
  final OpenFile file;
  final Options opts;

  Handle(this.file, this.opts) {
    {{probe}}
  }

  /// The owner of the node.
  String owner() {
    {{probe}}
    return file.inode.meta.owner;
  }

  /// Sets the owner of the node.
  void setOwner(String o) {
    {{probe}}
    {{layer "hso"}}file.inode.meta.owner = o;
  }

  /// Sets the group of the node.
  void setGroup(String g) {
    {{probe}}
    file.inode.meta.group = g;
  }

  /// Writes into the node that the handle holds.
  void write(String s) {
    {{probe}}
    file.inode.node.{{layer "hwn"}}write(s);
  }

  /// Writes the owner of the node, and with trace its group.
  void close(Out out) {
    {{probe}}
    out.{{layer "hco"}}close({{layer "hgo"}}file.inode.meta.owner);
    if (opts.trace) {
      out.stat(file.inode.meta.group);
    }
  }
}

/// Opens a node.
Handle open(Node n, Options opts) {
  {{probe}}
  return Handle(OpenFile(Inode(n.{{layer "hnm"}}meta(), n)), opts);
}

/// The descriptors of a process: two slots, each of which holds a handle or null.
class Table {
  final List<Handle?> slots = [null, null];

  /// The owner of the node that the first slot holds: the table, the slot, the open file, the inode, the attributes and the owner, five
  /// fields down.
  String first() {
    {{probe}}
    return slots[0]!.file.inode.meta.owner;
  }
}
