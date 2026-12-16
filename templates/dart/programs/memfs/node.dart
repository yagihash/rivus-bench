// The interface of the things that a file system holds, and two of them: a file and a link. The third, the directory, is in tree.dart,
// which holds the entries.
import 'model.dart';

/// A thing in the file system: it has a name, a text that is read and written, and attributes.
abstract interface class Node {
  String name();
  String read();
  void write(String s);
  Meta meta();
}

/// A file: its text is its body.
class File implements Node {
  final String _name;
  String _body;
  final Meta _meta;

  File(this._name, this._body, this._meta) {
    {{probe}}
  }

  @override
  String name() {
    {{probe}}
    return _name;
  }

  @override
  String read() {
    {{probe}}
    return _body;
  }

  @override
  void write(String s) {
    {{probe}}
    _body = s;
  }

  @override
  Meta meta() {
    {{probe}}
    return _meta;
  }
}

/// Makes a file with its attributes.
File newFile(String name, String body, Meta meta) {
  {{probe}}
  return File(name, body, meta);
}

/// A symbolic link: reading it gives its target, and writing it changes nothing.
class Link implements Node {
  final String _name;
  final String _target;
  final Meta _meta = Meta(owner: 'root', group: 'wheel', mode: '0777');

  Link(this._name, this._target) {
    {{probe}}
  }

  @override
  String name() {
    {{probe}}
    return _name;
  }

  @override
  String read() {
    {{probe}}
    return _target;
  }

  @override
  void write(String s) {
    {{probe}}
  }

  @override
  Meta meta() {
    {{probe}}
    return _meta;
  }
}

/// Makes a link to the target.
Link newLink(String name, String target) {
  {{probe}}
  return Link(name, target);
}
