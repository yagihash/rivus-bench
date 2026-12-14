// The read side of docsearch: the parser, the planner and the nodes behind one interface, the search that ranks and logs, and the cache of
// the pages, keyed by the normalised query. It calls the index and rank, and gets its log and the cache's report from the entry. The text
// library is imported by a prefix, because its Term (an analysed token) is not the Term node of a query.
import 'dart:math';

import 'index.dart' show Index;
import 'model.dart';
import 'rank.dart' as rank;
import 'text.dart' as tx;

/// A part of a query tree. match gives the postings that satisfy it: the documents, and the positions that matched.
abstract class Node {
  List<Posting> match(Index ix);
}

/// Matches the documents that have an analysed word.
class Term implements Node {
  final String text;

  Term(this.text) {
    {{probe}}
  }

  @override
  List<Posting> match(Index ix) {
    {{probe}}
    return ix.{{layer "qpost"}}postings(text);
  }
}

/// Matches the documents that have its words one after the other, at the distances that they have in the query.
class Phrase implements Node {
  final List<tx.Term> terms;

  Phrase(this.terms) {
    {{probe}}
  }

  @override
  List<Posting> match(Index ix) {
    {{probe}}
    final out = <Posting>[];
    final List<Posting> firsts = ix.postings(terms[0].text);
    for (final first in firsts) {
      final at = <int>[];
      final List<int> poss = first.pos;
      for (final pos in poss) {
        if (_follows(ix, first.doc, pos)) {
          at.add(pos);
        }
      }
      if (at.isNotEmpty) {
        out.add(Posting(first.doc, at));
      }
    }
    return out;
  }

  /// Whether the other words of the phrase come after the first one at [pos], in the document.
  bool _follows(Index ix, int doc, int pos) {
    {{probe}}
    for (final t in terms.sublist(1)) {
      if (!_has(ix.postings(t.text), doc, pos + t.pos - terms[0].pos)) {
        return false;
      }
    }
    return true;
  }
}

bool _has(List<Posting> ps, int doc, int pos) {
  {{probe}}
  for (final p in ps) {
    if (p.doc == doc && p.pos.contains(pos)) {
      return true;
    }
  }
  return false;
}

/// Matches what one of its nodes matches, and adds up the positions of a document.
class Any implements Node {
  final List<Node> nodes;

  Any(this.nodes) {
    {{probe}}
  }

  @override
  List<Posting> match(Index ix) {
    {{probe}}
    final all = <Posting>[];
    for (final n in nodes) {
      all.addAll(n.{{layer "qany"}}match(ix));
    }
    // A stable sort by document: List.sort is not, so the index in all breaks the ties.
    final List<int> order = [for (var i = 0; i < all.length; i++) i];
    int byDoc(int i, int j) {
      {{probe}}
      return all[i].doc != all[j].doc ? all[i].doc.compareTo(all[j].doc) : i.compareTo(j);
    }

    order.sort(byDoc);
    final out = <Posting>[];
    for (final i in order) {
      final p = all[i];
      if (out.isNotEmpty && out.last.doc == p.doc) {
        out.last.pos.addAll(p.pos);
      } else {
        out.add(Posting(p.doc, List<int>.of(p.pos)));
      }
    }
    return out;
  }
}

/// Drops the documents of an author from what its node matches.
class Filter implements Node {
  final Node inner;
  final String skip;

  Filter(this.inner, this.skip) {
    {{probe}}
  }

  @override
  List<Posting> match(Index ix) {
    {{probe}}
    final out = <Posting>[];
    for (final p in inner.{{layer "qfin"}}match(ix)) {
      if (ix.doc(p.doc).author != skip) {
        out.add(p);
      }
    }
    return out;
  }
}

/// Reads a query: bare words are terms, and the words between double quotes are a phrase. [an] is the analyzer of the words.
List<Node> parse(String q, tx.Analyzer an) {
  {{probe}}
  final nodes = <Node>[];
  final parts = q.split('"');
  for (var i = 0; i < parts.length; i++) {
    final List<tx.Term> ts = tx.{{layer "qpa"}}analyze(an, parts[i]);
    if (i % 2 == 1 && ts.length > 1) {
      nodes.add(Phrase(ts));
      continue;
    }
    for (final t in ts) {
      nodes.add(Term(t.text));
    }
  }
  return nodes;
}

/// Calls [visit] for [n] and for every node below it.
void walk(Node n, void Function(Node) visit) {
  {{probe}}
  visit{{layer "qvis"}}(n);
  switch (n) {
    case Any a:
      for (final c in a.nodes) {
        walk(c, visit);
      }
    case Filter f:
      walk(f.inner, visit);
  }
}

/// The words of the terms and phrases of a tree, in the order of the query.
List<String> words(Node n) {
  {{probe}}
  final ws = <String>[];
  void collect(Node m) {
    {{probe}}
    switch (m) {
      case Term v:
        ws.add(v.text);
      case Phrase v:
        for (final t in v.terms) {
          ws.add(t.text);
        }
    }
  }

  walk(n, collect);
  return ws;
}

/// Where a search reports: the query line, the page line, a line for each hit, the recency line, the snippet, the slow-query alert and,
/// from the cache, the key. The entry gives it the fake writes.
abstract class Log {
  void query(String line);
  void page(String line);
  void hit(String line);
  void recent(String line);
  void snippet(String line);
  void slow(String line);
  void cacheKey(String key);
}

/// The switches of a search; the scenarios leave slow off.
class Options {
  final bool slow;

  Options({this.slow = false}) {
    {{probe}}
  }
}

/// An entry of the synonym table: a query word, and the word that is searched with it.
class Pair {
  final String from;
  final String to;

  Pair(this.from, this.to) {
    {{probe}}
  }
}

/// The lower-cased words of [s], one space apart.
String norm(String s) {
  {{probe}}
  return tx.tokens(s.toLowerCase()).join(' ');
}

int _clamp(int v, int lo, int hi) {
  {{probe}}
  return min(max(v, lo), hi);
}

/// The terms that the table adds for the words, analysed like the words are.
List<Node> _synonyms(List<String> ws, List<Pair> table, tx.Analyzer an) {
  {{probe}}
  final extra = <Node>[];
  for (final w in ws) {
    for (final p in table) {
      if (p.from == w) {
        extra.add(Term(an.{{layer "qsyn"}}apply(p.to)));
      }
    }
  }
  return extra;
}

/// Reads a query into its tree and the words of the tree, in order. The synonym table adds a term for each word that it lists.
(Node, List<String>) plan(Query m, List<Pair> table) {
  {{probe}}
  final stem = tx.analyzerFor('stem');
  final nodes = {{layer "qparse"}}parse({{layer "qpt"}}m.text, stem);
  nodes.addAll(_synonyms(words(Any(nodes)), table, stem));
  final root = Filter(Any(nodes), m.filter);
  return (root, {{layer "qwords"}}words(root));
}

/// Keeps pages under their keys. Every lookup reports its key to [out], the log of the cache's owner.
class Cache {
  final void Function(String key) out;
  final List<String> _keys = [];
  final List<Page> _pages = [];

  Cache(this.out) {
    {{probe}}
  }

  /// A cache that reports its keys to the cacheKey of [lg]. The tear-off is written here, in the library that calls it: the take reads a
  /// call of a function value as explicit only when the library refers to the callee as a value.
  factory Cache.logTo(Log lg) {
    {{probe}}
    return Cache(lg.cacheKey);
  }

  Page? get(String key) {
    {{probe}}
    out{{layer "ckey"}}(key);
    for (var i = 0; i < _keys.length; i++) {
      if (_keys[i] == key) {
        return _pages[i];
      }
    }
    return null;
  }

  void put(String key, Page pg) {
    {{probe}}
    _keys.add(key);
    _pages.add(pg);
  }
}

/// Runs a query: it logs the query and the page, answers from the cache when it can, and else matches, ranks and logs each hit. A page
/// has at least 3 hits.
Page search(Index ix, Cache c, Log lg, Options opt, Query m, List<Pair> table) {
  {{probe}}
  final (root, ws) = {{layer "splan"}}plan(m, table);
  final raw = {{layer "qnorm"}}norm({{layer "qmt"}}m.text);
  final cursor = {{layer "qnormc"}}norm({{layer "qmc"}}m.cursor);
  final user = tx.analyzerFor('lower').{{layer "qlow"}}apply({{layer "qmu"}}m.user);
  var order = m.sort;
  order = 'score'; // top orders by score only: the sort key is read and put aside
  lg.{{layer "slog"}}query('user=' + user + ' q=' + raw + ' f=' + {{layer "qmf"}}m.filter);
  lg.{{layer "spage"}}page('size=' + {{layer "qms"}}m.size.toString() + ' cursor=' + cursor + ' sort=' + order);
  if (opt.slow) {
    lg.slow('slow q=' + m.text + ' size=' + m.size.toString() + ' user=' + m.user);
  }
  final key = tx.analyzerFor('fold').{{layer "qfold"}}apply({{layer "qmn"}}m.tenant) + '/' + {{layer "qmsa"}}m.salt.toString() + '/' + ws.join(' ');
  final cached = c.{{layer "sget"}}get(key);
  if (cached != null) {
    return cached;
  }
  final boost = rank.boost({{layer "qmb"}}m.boost);
  final soon = rank.boost(3);
  final tagged = rank.label({{layer "qmn2"}}m.tenant);
  final plain = rank.label('rank');
  final hits = <Hit>[];
  final List<Posting> posts = root.{{layer "smatch"}}match(ix);
  for (final post in posts) {
    final d = ix.{{layer "sdoc"}}doc(post.doc);
    final h = Hit(doc: post.doc, score: post.pos.length);
    // The file name and the language hint are highlighted too, though the words rarely match them: this makes those Hit fields pass through text.
    {{layer "hti"}}h.title = rank.{{layer "hhl"}}highlight(d.title, ws);
    {{layer "hau"}}h.author = rank.{{layer "hhla"}}highlight(d.author, ws);
    {{layer "hfi"}}h.file = rank.{{layer "hhlf"}}highlight(d.file, ws);
    {{layer "hla"}}h.lang = rank.{{layer "hhll"}}highlight(d.lang, ws);
    // Every query of the program has at least two words, so ws[1] is safe (a shorter one would throw).
    {{layer "hsn"}}h.snip = rank.{{layer "ssn"}}snippet(d.body, ws[1], 2);
    hits.add(h);
  }
  final List<Hit> best = rank.{{layer "stop"}}top(hits, _clamp({{layer "qmsk"}}m.size, 3, 50), boost);
  for (final h in best) {
    final label = tagged{{layer "ssort"}}(h);
    final score = boost{{layer "sprim"}}(h);
    lg.{{layer "shit"}}hit(label + ' ' + score.toString());
    final tag = plain{{layer "splain"}}(h);
    final recency = soon(h);
    lg.{{layer "srec"}}recent(tag + ' ' + recency.toString());
    lg.{{layer "ssnl"}}snippet({{layer "hsl"}}h.snip);
  }
  final pg = Page(best, hits.length);
  c.put(key, pg);
  return pg;
}
