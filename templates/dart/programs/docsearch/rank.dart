// Scores and orders hits. A scorer is a closure that a maker returns: the maker captures its weight or boost, so two scorers of one maker
// differ only in what they captured. top keeps the best hits and snippet cuts the text around a word. The corpus is ASCII, so a length or
// a position counts the same in bytes, UTF-16 units and characters.
import 'dart:math';

import 'model.dart';
import 'text.dart';

/// A scorer gives the score of a hit. A scorer is an object with a call method, and its maker captures the weight or the boost in a
/// field: the take names a closure only when it takes no parameter, and reads a function value that is made in one file and called in
/// another as an explicit call only when the caller's file names it, so a closure of a hit cannot be made here (Go: a func literal).
abstract class Scorer {
  int call(Hit h);
}

class _Weight implements Scorer {
  final int w;

  _Weight(this.w) {
    {{probe}}
  }

  @override
  int call(Hit h) {
    {{probe}}
    return h.score * w;
  }
}

class _Boost implements Scorer {
  final int by;

  _Boost(this.by) {
    {{probe}}
  }

  @override
  int call(Hit h) {
    {{probe}}
    return h.score + by;
  }
}

/// Scores a hit as its term frequency times [w].
Scorer weight(int w) {
  {{probe}}
  return _Weight(w);
}

/// Scores a hit as its term frequency plus [by].
Scorer boost(int by) {
  {{probe}}
  return _Boost(by);
}

/// A labeller shows a hit as a line of text.
abstract class Labeller {
  String call(Hit h);
}

class _Label implements Labeller {
  final String tag;

  _Label(this.tag) {
    {{probe}}
  }

  @override
  String call(Hit h) {
    {{probe}}
    return tag + ':' + {{layer "rlt"}}h.title;
  }
}

/// Makes the labeller that shows a hit as its title under a tag.
Labeller label(String tag) {
  {{probe}}
  return _Label(tag);
}

/// The words of [s], with the ones that stem to a word of the query in brackets.
String highlight(String s, List<String> words) {
  {{probe}}
  final out = <String>[];
  final List<String> toks = {{layer "rhtok"}}tokens(s);
  for (var t in toks) {
    if (words.contains(analyzerFor('stem').apply(t))) {
      t = '[' + t + ']';
    }
    out.add(t);
  }
  return out.join(' ');
}

/// Keeps the [k] best hits by [sc], the lower document first among equals.
List<Hit> top(List<Hit> hs, int k, Scorer sc) {
  {{probe}}
  final List<Hit> out = List<Hit>.of(hs);
  int better(Hit x, Hit y) {
    {{probe}}
    final a = sc{{layer "rtop"}}(x);
    final b = sc(y);
    return a != b ? b.compareTo(a) : x.doc.compareTo(y.doc);
  }

  out.sort(better);
  return out.length > k ? out.sublist(0, k) : out;
}

/// The words of [body] around the first word that stems to [w], [width] words on each side; a body without [w] starts at its first word.
String snippet(String body, String w, int width) {
  {{probe}}
  final List<String> ws = {{layer "rtok"}}tokens(body);
  var at = 0;
  for (var i = 0; i < ws.length; i++) {
    if (analyzerFor('stem').{{layer "rsn"}}apply(ws[i]) == w) {
      at = i;
      break;
    }
  }
  return ws.sublist(max(0, at - width), min(ws.length, at + width + 1)).join(' ');
}
