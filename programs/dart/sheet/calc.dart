// Computes the value of a formula tree.
import 'cell.dart';
import 'formula.dart';
import 'functions.dart';

/// Gives the current value of a cell.
abstract interface class Cells {
  Value at(Ref r);
}

/// Computes a node against the cells.
Value evaluate(Node node, Cells cells) {
  
  switch (node) {
    case Lit(:final value):
      return value;
    case CellNode(:final ref):
      return cells.at(ref);
    case Binary(:final op, :final left, :final right):
      final a = evaluate(left, cells);
      final b = evaluate(right, cells);
      return _binary(op, a, b);
    case Call():
      return _call(node, cells);
    case Span():
      return Failure('range outside a function');
  }
}

Value _call(Call call, Cells cells) {
  
  final fn = functions[call.name];
  if (fn == null) {
    return Failure('no function ${call.name}');
  }
  final args = <Value>[];
  for (final a in call.args) {
    if (a is Span) {
      for (final r in a.range.refs) {
        args.add(cells.at(r));
      }
    } else {
      args.add(evaluate(a, cells));
    }
  }
  return fn(args);
}

Value _binary(String op, Value left, Value right) {
  
  if (left is Failure) {
    return left;
  }
  if (right is Failure) {
    return right;
  }
  if (op == '&') {
    return Label(left.text + right.text);
  }
  if (left is Label || right is Label) {
    return op == '=' ? _truth(left.text == right.text) : Failure('not a number');
  }
  final a = left is Number ? left.number : 0;
  final b = right is Number ? right.number : 0;
  return switch (op) {
    '+' => Number(a + b),
    '-' => Number(a - b),
    '*' => Number(a * b),
    '/' => b == 0 ? Failure('divide by zero') : Number(a ~/ b),
    '<' => _truth(a < b),
    '>' => _truth(a > b),
    _ => _truth(a == b),
  };
}

Value _truth(bool holds) {
  
  return Number(holds ? 1 : 0);
}
