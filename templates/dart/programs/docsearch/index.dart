// The inverted index of docsearch. A document is analysed into terms, and the terms go into the shard of the document as postings: the
// documents that have the term, and the positions in them. A shard has one dictionary for every field; the analyzers remember which terms
// they produced, so the snapshot has a section for each analyzer. The store keeps the documents. The caller runs flush in a finally, which
// writes the snapshot.
import 'model.dart';
import 'text.dart';

/// Where the index reports: the snapshot (a section for each dictionary and one for the stored documents), the audit file and the error
/// text. The entry gives it the fake writes.
abstract class Out {
  void terms(String line);
  void tags(String line);
  void names(String line);
  void docs(String line);
  void audit(String line);
  void err(String text);
}

/// The switches of an index; the scenarios leave both off.
class Options {
  final bool verbose;
  final bool dump;

  Options({this.verbose = false, this.dump = false}) {
    {{probe}}
  }
}

/// The author that update stamps on a document it has replaced.
const editor = 'editor';

typedef Dict = Map<String, List<Posting>>;

/// A set of shards and the store of the documents; a document lives in the shard that its id picks.
class Index {
  late Options _opt;
  late Out _out;
  final List<Dict> _shards = [];
  final Map<int, Doc> _docs = {};
  final Map<String, int> _files = {};
  int _next = 0;
  late Analyzer _stem, _lower, _fold;

  /// Makes the index ready: it reports to [out], and has two empty shards.
  void open(Out out, Options opt) {
    {{probe}}
    _opt = opt;
    _out = out;
    _stem = analyzerFor('stem');
    _lower = analyzerFor('lower');
    _fold = analyzerFor('fold');
    for (var i = 0; i < 2; i++) {
      _shards.add({});
    }
  }

  /// Indexes the text of [d] into its shard, and keeps the document and its file name.
  void _put(Doc d) {
    {{probe}}
    final s = _shards[d.id % _shards.length];
    {{layer "ixt"}}_fill(s, _stem, d.id, d.title);
    {{layer "ixb"}}_fill(s, _stem, d.id, d.body);
    {{layer "ixg"}}_fill(s, _lower, d.id, d.tags.join(' '));
    {{layer "ixa"}}_fill(s, _fold, d.id, d.author);
    {{layer "dput"}}_docs[d.id] = d;
    _files[d.file] = d.id;
  }

  /// Indexes a document, gives it the next id and audits it.
  int add(Doc doc) {
    {{probe}}
    final d = doc.copy(id: _next);
    _next++;
    _put(d);
    final tag = _first(d.tags);
    _out.{{layer "aud"}}audit('add ${d.id} ' + {{layer "adf"}}d.file + ' #$tag');
    if (_opt.verbose) {
      _out.audit('title ' + d.title);
    }
    if (_opt.dump) {
      _out.err('dump ' + d.body);
    }
    return d.id;
  }

  /// Replaces a document: the new text is indexed in place of the old one, and the author of the revision is the editor.
  bool update(int id, Doc doc) {
    {{probe}}
    if (!_docs.containsKey(id)) {
      _out.err('no such document $id');
      return false;
    }
    _drop(id);
    final d = doc.copy(id: id, author: editor);
    _put(d);
    _out.audit('update $id ' + d.file + ' by ' + d.author);
    return true;
  }

  /// Drops the document that was read from [file]. A file that no document came from is an error.
  bool removeFile(String file) {
    {{probe}}
    final id = _files[file];
    if (id == null) {
      _out.{{layer "er"}}err('no such file ' + file);
      return false;
    }
    _out.{{layer "raud"}}audit('remove $id ' + ({{layer "rdget"}}_docs[id] ?? Doc.empty).file);
    _drop(id);
    return true;
  }

  /// Removes the postings, the stored document and the file entry of a document.
  void _drop(int id) {
    {{probe}}
    for (final s in _shards) {
      _strip(s, id);
    }
    _files.remove((_docs[id] ?? Doc.empty).file);
    _docs.remove(id);
  }

  /// The postings of a term, shard by shard and sorted by document. A document has one posting of a term, so no two are equal.
  List<Posting> postings(String term) {
    {{probe}}
    final List<Posting> out = <Posting>[];
    for (final s in _shards) {
      out.addAll({{layer "pget"}}s[term] ?? const <Posting>[]);
    }
    int byDoc(Posting a, Posting b) {
      {{probe}}
      return a.doc.compareTo(b.doc);
    }

    out.sort(byDoc);
    return out;
  }

  /// The stored document with the id.
  Doc doc(int id) {
    {{probe}}
    return _docs[id] ?? Doc.empty;
  }

  /// The terms that the analyzer of a field ("terms": stem, "tags": lower or "names": fold) produced and that the index still has, once each
  /// and in order.
  List<String> terms(String field) {
    {{probe}}
    final a = switch (field) {
      'tags' => _lower,
      'names' => _fold,
      _ => _stem,
    };
    final live = <String>[];
    for (final t in _vocab(a)) {
      for (final s in _shards) {
        if (s.containsKey(t)) {
          live.add(t);
          break;
        }
      }
    }
    return live;
  }

  /// Writes the snapshot: the terms of each analyzer, shard by shard, and then the stored documents by id. The caller runs it in a finally.
  void flush() {
    {{probe}}
    for (final s in _shards) {
      _dump(s, _stem, _out.terms);
      _dump(s, _lower, _out.tags);
      _dump(s, _fold, _out.names);
    }
    final ids = _docs.keys.toList()..sort();
    for (final id in ids) {
      final d = {{layer "dget"}}_docs[id] ?? Doc.empty;
      _out.{{layer "dd"}}docs('$id ' + {{layer "dtit"}}d.title + ' by ' + d.author);
    }
  }
}

/// Records that a term occurs in [doc] at [pos]: a new posting, or one more position of the last posting when it is of the same document.
List<Posting> _post(List<Posting>? ps, int doc, int pos) {
  {{probe}}
  final l = ps ?? <Posting>[];
  if (l.isNotEmpty && l.last.doc == doc) {
    l.last.pos.add(pos);
    return l;
  }
  l.add(Posting(doc, [pos]));
  return l;
}

/// Puts the terms of [s], analysed by [a], into [dst].
void _fill(Dict dst, Analyzer a, int doc, String s) {
  {{probe}}
  final List<Term> terms = {{layer "ana"}}analyze(a, s);
  for (final t in terms) {
    {{layer "pst"}}dst[t.text] = _post(dst[t.text], doc, t.pos);
  }
}

String _first(List<String> tags) {
  {{probe}}
  return tags.isEmpty ? '' : tags[0];
}

void _strip(Dict m, int id) {
  {{probe}}
  for (final t in _keys(m)) {
    final keep = <Posting>[];
    for (final p in m[t]!) {
      if (p.doc != id) {
        keep.add(p);
      }
    }
    if (keep.isEmpty) {
      m.remove(t);
    } else {
      m[t] = keep;
    }
  }
}

/// The terms of a dictionary in order: no output of the index depends on the order of a map.
List<String> _keys(Dict m) {
  {{probe}}
  return m.keys.toList()..sort();
}

/// A posting's positions as pos,pos,.
String _positions(List<int> ps) {
  {{probe}}
  var s = '';
  for (final pos in ps) {
    s += '$pos,';
  }
  return s;
}

/// The snapshot line of a term: the term, then each posting as doc:pos,pos,.
String _line(String t, List<Posting> ps) {
  {{probe}}
  for (final p in ps) {
    t += ' ${p.doc}:' + _positions(p.pos);
  }
  return t;
}

/// The terms that an analyzer produced, once each and in order.
List<String> _vocab(Analyzer a) {
  {{probe}}
  final vs = List<String>.of(a.{{layer "avo"}}vocab())..sort();
  final out = <String>[];
  for (final v in vs) {
    if (out.isEmpty || out.last != v) {
      out.add(v);
    }
  }
  return out;
}

/// Writes the terms of an analyzer that the dictionary still has.
void _dump(Dict m, Analyzer a, void Function(String) w) {
  {{probe}}
  for (final t in _vocab(a)) {
    final ps = m[t];
    if (ps != null) {
      final l = _line(t, ps);
      w{{layer "dw"}}(l);
    }
  }
}
