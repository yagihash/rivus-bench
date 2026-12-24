// Turns the text of a formula into a tree.
import 'cell.dart';
import 'lex.dart';

/// A part of a formula.
sealed class Node {
  /// The cells that the node reads.
  List<Ref> get refs;
}

/// A constant.
class Lit extends Node {
  final Value value;

  Lit(this.value);

  @override
  List<Ref> get refs => const [];
}

/// Reads one cell.
class CellNode extends Node {
  final Ref ref;

  CellNode(this.ref);

  @override
  List<Ref> get refs => [ref];
}

/// Reads a range of cells.
class Span extends Node {
  final Range range;

  Span(this.range);

  @override
  List<Ref> get refs => range.refs;
}

/// Joins two operands by an operator.
class Binary extends Node {
  final String op;
  final Node left;
  final Node right;

  Binary(this.op, this.left, this.right);

  @override
  List<Ref> get refs => [...left.refs, ...right.refs];
}

/// Applies a named function to its arguments.
class Call extends Node {
  final String name;
  final List<Node> args;

  Call(this.name, this.args);

  @override
  List<Ref> get refs {
    {{probe}}
    return [for (final a in args) ...a.refs];
  }
}

/// Reads a formula, written without its leading equals sign.
Node parseFormula(String formula) {
  {{probe}}
  final parser = _Parser(scan(formula));
  final node = parser.compare();
  if (parser.peek.kind != Kind.end) {
    throw FormatException('trailing ${parser.peek.text}');
  }
  return node;
}

class _Parser {
  final List<Token> tokens;
  int pos = 0;

  _Parser(this.tokens);

  Token get peek => tokens[pos];

  Token next() {
    {{probe}}
    final token = tokens[pos];
    if (token.kind != Kind.end) {
      pos++;
    }
    return token;
  }

  bool accept(String symbol) {
    {{probe}}
    if (peek.kind == Kind.symbol && peek.text == symbol) {
      pos++;
      return true;
    }
    return false;
  }

  Node compare() {
    {{probe}}
    final left = sum();
    for (final op in const ['<', '>', '=']) {
      if (accept(op)) {
        return Binary(op, left, sum());
      }
    }
    return left;
  }

  Node sum() {
    {{probe}}
    var left = term();
    while (peek.kind == Kind.symbol && const ['+', '-', '&'].contains(peek.text)) {
      final op = next().text;
      left = Binary(op, left, term());
    }
    return left;
  }

  Node term() {
    {{probe}}
    var left = factor();
    while (peek.kind == Kind.symbol && const ['*', '/'].contains(peek.text)) {
      final op = next().text;
      left = Binary(op, left, factor());
    }
    return left;
  }

  Node factor() {
    {{probe}}
    final token = next();
    switch (token.kind) {
      case Kind.number:
        return Lit(Number(token.number));
      case Kind.quoted:
        return Lit(Label(token.text));
      case Kind.name:
        return accept('(') ? call(token.text) : reference(token.text);
      case Kind.symbol when token.text == '(':
        final node = compare();
        if (!accept(')')) {
          throw FormatException('missing )');
        }
        return node;
      case Kind.symbol || Kind.end:
        throw FormatException('unexpected ${token.text}');
    }
  }

  Node call(String name) {
    {{probe}}
    final args = <Node>[];
    if (accept(')')) {
      return Call(name, args);
    }
    while (true) {
      args.add(compare());
      if (accept(')')) {
        return Call(name, args);
      }
      if (!accept(',')) {
        throw FormatException('missing , in $name');
      }
    }
  }

  Node reference(String name) {
    {{probe}}
    final from = parseRef(name);
    if (from == null) {
      throw FormatException('unknown name $name');
    }
    if (!accept(':')) {
      return CellNode(from);
    }
    final end = next();
    final to = parseRef(end.text);
    if (to == null) {
      throw FormatException('bad range end ${end.text}');
    }
    return Span(Range(from, to));
  }
}
