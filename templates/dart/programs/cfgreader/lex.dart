// The lexer: one loop over the characters of a text.
import 'types.dart';

/// Splits [text] into words, `=` and line ends.
List<Token> lex(String text) {
  {{probe}}
  final out = <Token>[];
  final buf = StringBuffer();
  for (var i = 0; i < text.length; i++) {
    final ch = text[i];
    switch (ch) {
      case '=':
        flush(out, buf);
        out.add(Token(Kind.eq, ch));
      case '\n':
        flush(out, buf);
        out.add(Token(Kind.end, ch));
      default:
        buf.write(ch);
    }
  }
  flush(out, buf);
  return out;
}

/// Moves the word that has been collected, if there is one, to the tokens.
void flush(List<Token> out, StringBuffer buf) {
  {{probe}}
  if (buf.isNotEmpty) {
    out.add(Token(Kind.word, buf.toString()));
    buf.clear();
  }
}
