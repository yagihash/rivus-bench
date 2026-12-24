// The books of all symbols, and the way to a resting order by the name its owner has for it.
import 'book.dart';

/// Holds the books of all symbols and finds a resting order by account and reference.
class Market {
  final Map<String, Book> _books = {};
  final Map<(String, String), Order> _index = {};
  final List<Order> _resting = [];

  /// The book of the symbol, made when the symbol is new.
  Book book(String symbol) {
    
    return _books[symbol] ??= Book(symbol);
  }

  /// The resting order of the account that has the reference.
  Order? find(String account, String ref) {
    
    return _index[(account, ref)];
  }

  /// Puts an order on the book of its symbol.
  void rest(Order o) {
    
    _index[(o.account, o.ref)] = o;
    _resting.add(o);
    book(o.symbol).add(o);
  }

  /// Takes a resting order off its book.
  void pull(Order o) {
    
    _index.remove((o.account, o.ref));
    _resting.remove(o);
    book(o.symbol).remove(o);
  }

  /// The resting orders of the account, oldest first.
  List<Order> of(String account) {
    
    final mine = <Order>[];
    for (final o in _resting) {
      if (o.account == account) {
        mine.add(o);
      }
    }
    return mine;
  }
}
