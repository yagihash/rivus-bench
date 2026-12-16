// The directories of memfs: a directory keeps its entries in the order they were added, finds one by its name, and lists them. The listing
// and the export of the first entry are written to an out.
import 'model.dart';
import 'node.dart';

/// A name in a directory and the node that it names. Two entries may name one node (a hard link).
class Entry {
  String name;
  Node node;

  Entry(this.name, this.node) {
    
  }
}

/// Makes an entry.
Entry newEntry(String name, Node n) {
  
  return Entry(name, n);
}

/// A directory; it is a node too.
class Dir implements Node {
  final String _name;
  final List<Entry> _ents = [];
  final Meta _meta = Meta(owner: 'root', group: 'wheel', mode: '0755');

  Dir(this._name) {
    
  }

  @override
  String name() {
    
    return _name;
  }

  @override
  String read() {
    
    var text = '';
    for (final e in _ents) {
      text += e.name + ',';
    }
    return text;
  }

  @override
  void write(String s) {
    
  }

  @override
  Meta meta() {
    
    return _meta;
  }

  /// Puts a node into the directory under a name.
  void add(String name, Node n) {
    
    _ents.add(newEntry(name, n));
  }

  /// Makes a second name for the node that the name existing holds: a hard link.
  void link(String name, String existing) {
    
    final n = open(existing);
    add(name, n!);
  }

  /// The node that the first entry with the name holds, and null when there is none.
  Node? open(String name) {
    
    for (final e in _ents) {
      if (e.name == name) {
        return e.node;
      }
    }
    return null;
  }

  /// The entries in the order they were added.
  List<Entry> entries() {
    
    return _ents;
  }

  /// Writes the text into every node of the directory, through each entry.
  void fill(String text) {
    
    _ents.forEach((e) {
      
      e.node.write(text);
    });
  }
}

/// Makes an empty directory.
Dir newDir(String name) {
  
  return Dir(name);
}

/// The path of a name in a directory.
String join(String dir, String name) {
  
  return dir + '/' + name;
}

/// A row of a listing: the name of an entry and its owner.
class Line {
  final String name;
  final String owner;

  Line(this.name, this.owner) {
    
  }
}

/// Turns the entries into the rows of a listing.
List<Line> rows(List<Entry> es) {
  
  final List<Entry> list = es;
  return list.map((e) => Line(e.name, e.node.meta().owner)).toList();
}

/// Writes the listing of a directory, the owners of its entries in order, as one page.
void ls(Dir d, Out out) {
  
  final page = rows(d.entries()).fold('', (acc, l) => acc + l.owner + ';');
  out.ls(page);
}

/// Writes the name of the first entry.
void head(Dir d, Out out) {
  
  final first = d.entries().first;
  out.export(first.name);
}

/// Writes the text of the first entry that has the name to the usage line, and nothing when there is none.
void scan(Dir d, String name, Out out) {
  
  for (final e in d.entries()) {
    if (e.name == name) {
      out.du(e.node.read());
      return;
    }
  }
}

/// Gives the first entry that is called old the name to, and returns the line that says so, or '' when there is no such entry.
String rename(Dir d, String old, String to) {
  
  for (final e in d.entries()) {
    if (e.name == old) {
      e.name = to;
      return old + ' -> ' + to;
    }
  }
  return '';
}

/// Finds a node by its name. A miss is written to the error text, with the name and the hint; a hit writes nothing.
Node? lookup(Dir d, String name, String hint, Out out) {
  
  final n = d.open(name);
  if (n == null) {
    out.err('no such file: ' + name + ' (' + hint + ')');
  }
  return n;
}

/// Calls the visit for each entry in order.
void walk(Dir d, void Function(Entry e) visit) {
  
  for (final e in d.entries()) {
    visit(e);
  }
}
