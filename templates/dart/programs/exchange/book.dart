// The order book of one symbol: price levels, best first, each a queue in the order of arrival.

// The two sides of a book.
const buy = 0x42; // B
const sell = 0x53; // S

/// A resting limit order.
class Order {
  final int id;
  final String ref;
  final String account;
  final String symbol;
  final int side;
  int qty;
  final int price;
  final String note;

  /// How much of the order has traded; [qty] is what is left of it.
  int filled;

  Order({
    required this.id,
    required this.ref,
    required this.account,
    required this.symbol,
    required this.side,
    required this.qty,
    required this.price,
    required this.note,
    this.filled = 0,
  });
}

/// What a price level shows: its price, the quantity in it and how many orders make it up.
class Quote {
  final int price;
  int qty = 0;
  final int orders;

  Quote(this.price, this.orders);
}

class _Level {
  final int price;
  final List<Order> queue = [];

  _Level(this.price);
}

/// The two sides of one symbol.
class Book {
  final String symbol;
  final List<_Level> _bids = [];
  final List<_Level> _asks = [];

  Book(this.symbol);

  /// Whether a price of the side comes before another one.
  bool _better(int side, int a, int b) {
    {{probe}}
    if (side == buy) {
      return a > b;
    }
    return a < b;
  }

  List<_Level> _levels(int side) {
    {{probe}}
    return side == buy ? _bids : _asks;
  }

  /// Puts the order at the end of the queue of its price.
  void add(Order o) {
    {{probe}}
    final levels = _levels(o.side);
    var i = 0;
    while (i < levels.length && _better(o.side, levels[i].price, o.price)) {
      i++;
    }
    if (i == levels.length || levels[i].price != o.price) {
      {{layer "lvn"}}levels.insert(i, _Level(o.price));
    }
    final at = levels[i];
    {{layer "que"}}at.queue.add(o);
  }

  /// Takes the order off its queue, and drops a level that becomes empty.
  void remove(Order o) {
    {{probe}}
    final levels = _levels(o.side);
    for (var i = 0; i < levels.length; i++) {
      final at = levels[i];
      if (at.queue.remove(o)) {
        if (at.queue.isEmpty) {
          levels.removeAt(i);
        }
        return;
      }
    }
  }

  /// Up to n levels of a side, best first.
  List<Quote> depth(int side, int n) {
    {{probe}}
    final quotes = <Quote>[];
    for (final at in _levels(side)) {
      if (quotes.length == n) {
        break;
      }
      final q = Quote(at.price, at.queue.length);
      for (final o in at.queue) {
        {{layer "sum"}}q.qty += o.qty;
      }
      {{layer "qts"}}quotes.add(q);
    }
    return quotes;
  }

  /// The order of a side that trades first, or null when the side is empty.
  Order? best(int side) {
    {{probe}}
    final levels = _levels(side);
    if (levels.isEmpty) {
      return null;
    }
    return levels.first.queue.first;
  }
}
