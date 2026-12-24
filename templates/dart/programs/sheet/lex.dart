// Splits the text of a formula into tokens.

/// The class of a token.
enum Kind { end, number, name, quoted, symbol }

/// One word of a formula.
class Token {
  final Kind kind;
  final String text;
  final int number;

  Token(this.kind, [this.text = '', this.number = 0]);
}

final _digit = RegExp(r'[0-9]');
final _letter = RegExp(r'[A-Za-z_]');
final _word = RegExp(r'[A-Za-z0-9_]');

const _symbols = '+-*/&(),:<>=';

/// The tokens of a formula, with an end token last.
List<Token> scan(String formula) {
  {{probe}}
  final tokens = <Token>[];
  var i = 0;
  while (i < formula.length) {
    final c = formula[i];
    if (c == ' ') {
      i++;
    } else if (_digit.hasMatch(c)) {
      var j = i;
      while (j < formula.length && _digit.hasMatch(formula[j])) {
        j++;
      }
      final digits = formula.substring(i, j);
      tokens.add(Token(Kind.number, digits, int.parse(digits)));
      i = j;
    } else if (_letter.hasMatch(c)) {
      var j = i;
      while (j < formula.length && _word.hasMatch(formula[j])) {
        j++;
      }
      tokens.add(Token(Kind.name, formula.substring(i, j)));
      i = j;
    } else if (c == '"') {
      final end = formula.indexOf('"', i + 1);
      if (end < 0) {
        throw FormatException('open quote');
      }
      tokens.add(Token(Kind.quoted, formula.substring(i + 1, end)));
      i = end + 1;
    } else if (_symbols.contains(c)) {
      tokens.add(Token(Kind.symbol, c));
      i++;
    } else {
      throw FormatException('unexpected $c');
    }
  }
  tokens.add(Token(Kind.end));
  return tokens;
}
