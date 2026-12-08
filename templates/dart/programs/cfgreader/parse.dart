// The parser: a switch over the kind of each token.
import 'types.dart';

/// What the parser gives back: the entries, and the lines it could not read.
class Parsed {
  final List<Entry> entries = [];
  final List<Problem> problems = [];
}

/// Reads `word = word` lines; anything else is a problem of its line.
Parsed parse(List<Token> toks) {
  {{probe}}
  final out = Parsed();
  var line = 1;
  var i = 0;
  while (i < toks.length) {
    final t = toks[i];
    switch (t.kind) {
      case Kind.word:
        if (i + 2 < toks.length && toks[i + 1].kind == Kind.eq && toks[i + 2].kind == Kind.word) {
          out.entries.add(Entry(t.text, toks[i + 2].text));
          i += 2;
        } else {
          out.problems.add(Problem(line, t.text));
        }
      case Kind.eq:
        out.problems.add(Problem(line, t.text));
      case Kind.end:
        line++;
    }
    i++;
  }
  return out;
}
