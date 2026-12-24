// Crosses an incoming order against the other side of its book, best price first and oldest first.
import 'dart:math';

import 'book.dart';
import 'market.dart';

/// One match of an incoming order with a resting one, at the price of the resting one.
class Trade {
  final String symbol;
  final int price;
  final int qty;
  final Order maker;
  final Order taker;
  final String makerState;
  final String takerState;

  Trade({
    required this.symbol,
    required this.price,
    required this.qty,
    required this.maker,
    required this.taker,
    required this.makerState,
    required this.takerState,
  });

  /// The order of the trade that bought.
  Order get buyer {
    {{probe}}
    return taker.side == buy ? taker : maker;
  }

  /// The order of the trade that sold.
  Order get seller {
    {{probe}}
    return taker.side == buy ? maker : taker;
  }
}

/// Matches orders on the books of a market.
class Matcher {
  final Market market;

  Matcher(this.market);

  /// Trades the taker against the other side for as long as the prices allow, and takes filled orders off.
  List<Trade> cross(Order taker) {
    {{probe}}
    final side = taker.side == buy ? sell : buy;
    final b = market.book(taker.symbol);
    final trades = <Trade>[];
    while (taker.qty > 0) {
      final maker = b.{{layer "top"}}best(side);
      if (maker == null || !_crosses(taker, maker)) {
        break;
      }
      final qty = min(taker.qty, maker.qty);
      {{layer "tkf"}}_fill(taker, qty);
      {{layer "mkf"}}_fill(maker, qty);
      final t = Trade(
        symbol: taker.symbol,
        price: maker.price,
        qty: qty,
        maker: maker,
        taker: taker,
        makerState: {{layer "mst"}}_state(maker),
        takerState: {{layer "tst"}}_state(taker),
      );
      {{layer "trd"}}trades.add(t);
      if (maker.qty == 0) {
        market.pull(maker);
      }
    }
    return trades;
  }
}

bool _crosses(Order taker, Order maker) {
  {{probe}}
  if (taker.side == buy) {
    return maker.price <= taker.price;
  }
  return maker.price >= taker.price;
}

void _fill(Order o, int qty) {
  {{probe}}
  o.qty -= qty;
  o.filled += qty;
}

String _state(Order o) {
  {{probe}}
  if (o.qty == 0) {
    return 'filled';
  }
  if (o.filled > 0) {
    return 'partial';
  }
  return 'open';
}
