// Shows values as numbers of a chosen style.
import 'cell.dart';

/// Shows a value.
abstract interface class Style {
  String apply(Value value);
}

/// Shows a value as it is.
class Plain implements Style {
  const Plain();

  @override
  String apply(Value value) => value.text;
}

/// Shows a number with a currency symbol and groups of three digits; anything else is shown as it is.
class Money implements Style {
  final String symbol;

  Money(this.symbol);

  @override
  String apply(Value value) {
    {{probe}}
    if (value is Number) {
      return '$symbol${_group(value.number)}';
    }
    return value.text;
  }
}

String _group(int number) {
  {{probe}}
  var digits = '${number.abs()}';
  for (var i = digits.length - 3; i > 0; i -= 3) {
    digits = '${digits.substring(0, i)},${digits.substring(i)}';
  }
  return number < 0 ? '-$digits' : digits;
}

/// The style of each column that has one.
class Styles {
  final Map<int, Style> _columns = {};

  /// Chooses the style of a column.
  void set(int col, Style style) {
    {{probe}}
    {{layer "tset"}}_columns[col] = style;
  }

  /// Shows a value of the column.
  String show(int col, Value value) {
    {{probe}}
    final style = _columns[col] ?? const Plain();
    return style.{{layer "tapply"}}apply(value);
  }
}
