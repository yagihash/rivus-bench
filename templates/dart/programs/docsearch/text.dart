// Turns the text of a field into terms: a tokenizer, a stop list and the analyzers that normalise a token. The analyzers are three types
// behind one interface, and analyzerFor chooses one by its name. The corpus is ASCII, so bytes, UTF-16 units and characters agree wherever
// a length or a position is taken here.

/// Analyzers normalise tokens, and remember the ones they have produced: their vocabulary, which the index writes to the snapshot and the
/// suggestions list.
abstract class Analyzer {
  String apply(String tok);
  List<String> vocab();
}

/// Lower keeps the token as it is, in lower case.
class Lower implements Analyzer {
  final List<String> _seen = [];

  @override
  String apply(String tok) {
    {{probe}}
    final t = tok.toLowerCase();
    {{layer "alo"}}_seen.add(t);
    return t;
  }

  @override
  List<String> vocab() {
    {{probe}}
    return _seen;
  }
}

const _accents = [('é', 'e'), ('è', 'e'), ('ü', 'u'), ('ö', 'o'), ('ñ', 'n')];

String _unaccent(String s) {
  {{probe}}
  for (final a in _accents) {
    s = s.replaceAll(a.$1, a.$2);
  }
  return s;
}

/// Fold lower-cases and strips the accents of a token.
class Fold implements Analyzer {
  final List<String> _seen = [];

  @override
  String apply(String tok) {
    {{probe}}
    final t = _unaccent(tok.toLowerCase());
    {{layer "afo"}}_seen.add(t);
    return t;
  }

  @override
  List<String> vocab() {
    {{probe}}
    return _seen;
  }
}

/// Stem lower-cases a token and cuts a plural or an -ing ending.
class Stem implements Analyzer {
  final List<String> _seen = [];

  @override
  String apply(String tok) {
    {{probe}}
    var t = tok.toLowerCase();
    for (final suf in ['ing', 'es', 's']) {
      if (t.length > suf.length + 2 && t.endsWith(suf)) {
        t = t.substring(0, t.length - suf.length);
        break;
      }
    }
    {{layer "ast"}}_seen.add(t);
    return t;
  }

  @override
  List<String> vocab() {
    {{probe}}
    return _seen;
  }
}

/// The analyzer called [name]; an unknown name gets Lower.
Analyzer analyzerFor(String name) {
  {{probe}}
  switch (name) {
    case 'stem':
      return Stem();
    case 'fold':
      return Fold();
  }
  return Lower();
}

const _stop = ['a', 'an', 'and', 'of', 'the', 'to'];

final _word = RegExp(r'[\p{L}\p{N}-]+', unicode: true);

/// Splits [s] into words: letters, digits and hyphens stay inside a word.
List<String> tokens(String s) {
  {{probe}}
  final out = <String>[];
  for (final m in _word.allMatches(s)) {
    out.add(m[0]!);
  }
  return out;
}

/// An analysed token and the position that it had in the text.
class Term {
  final String text;
  final int pos;

  Term(this.text, this.pos) {
    {{probe}}
  }
}

/// Tokenizes [s], applies [a] to each token and drops the stop words. A dropped word still counts in the positions, as phrase queries need.
List<Term> analyze(Analyzer a, String s) {
  {{probe}}
  final out = <Term>[];
  final toks = tokens(s);
  for (var i = 0; i < toks.length; i++) {
    final t = a.{{layer "an"}}apply(toks[i]);
    if (!_stop.contains(t)) {
      out.add(Term(t, i));
    }
  }
  return out;
}
