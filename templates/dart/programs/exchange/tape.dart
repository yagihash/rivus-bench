// The record of the trades as the market sees them, without the names of the accounts.

class _Total {
  int qty = 0;
  int value = 0;
}

/// Adds up the trades of each symbol.
class Tape {
  final Map<String, _Total> _totals = {};

  /// Records a trade and returns its line: the symbol, the price, the quantity and the volume of the day so far.
  String add(String symbol, int price, int qty) {
    {{probe}}
    final sum = _totals[symbol] ??= _Total();
    {{layer "vol"}}sum.qty += qty;
    {{layer "val"}}sum.value += price * qty;
    return '$symbol,$price,$qty,${sum.qty}';
  }

  /// The volume-weighted price of a symbol that has traded.
  int average(String symbol) {
    {{probe}}
    final sum = _totals[symbol]!;
    return sum.value ~/ sum.qty;
  }

  /// The symbols that have traded, in order.
  List<String> symbols() {
    {{probe}}
    return _totals.keys.toList()..sort();
  }
}
