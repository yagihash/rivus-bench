// The gateway takes the byte stream of the members, checks each request and keeps the books.
import 'dart:typed_data';

import 'account.dart';
import 'book.dart';
import 'frame.dart';
import 'ledger.dart';
import 'market.dart';
import 'match.dart';
import 'message.dart';
import 'reply.dart';
import 'settle.dart';
import 'tape.dart';

/// What the gateway writes: replies to the members, the blotter of accepted orders, the audit trail, the exposure report,
/// the journal of the ledger, the tape and the settlement file.
abstract interface class Out {
  void send(Uint8List frame);
  void blot(Order o);
  void audit(String line);
  void exposure(String line);
  void post(Entry entry);
  void printLine(String line);
  void settle(String line);
}

/// One session of the order gateway.
class Gateway {
  final Reframer _stream = Reframer();
  final Registry _accounts = Registry();
  final Market _market = Market();
  late final Matcher _matcher = Matcher(_market);
  final Ledger _ledger = Ledger();
  final Tape _tape = Tape();
  final Out _out;
  late final Map<int, bool Function(Uint8List)> _routes;
  int _lastId = 0;

  Gateway(this._out) {
    
    _routes = {
      tOpen: (body) {
        
        final m = parseOpen(body);
        if (m != null) {
          _open(m);
        }
        return m != null;
      },
      tNew: (body) {
        
        final m = parseNew(body);
        if (m != null) {
          _enter(m);
        }
        return m != null;
      },
      tModify: (body) {
        
        final m = parseModify(body);
        if (m != null) {
          _modify(m);
        }
        return m != null;
      },
      tCancel: (body) {
        
        final m = parseCancel(body);
        if (m != null) {
          _cancel(m);
        }
        return m != null;
      },
      tCancelAll: (body) {
        
        final m = parseCancelAll(body);
        if (m != null) {
          _cancelAll(m);
        }
        return m != null;
      },
      tDepth: (body) {
        
        final m = parseDepth(body);
        if (m != null) {
          _depth(m);
        }
        return m != null;
      },
      tExposure: (body) {
        
        final m = parseExposure(body);
        if (m != null) {
          _exposure(m);
        }
        return m != null;
      },
      tClose: (body) {
        
        final m = parseClose(body);
        if (m != null) {
          _closeDay(m);
        }
        return m != null;
      },
    };
  }

  /// Takes the next chunk of the stream and serves the requests that are whole now.
  void receive(List<int> chunk) {
    
    for (final f in _stream.feed(chunk)) {
      final route = _routes[f.type];
      if (route == null || !route(f.body)) {
        _reject('', 'bad frame');
      }
    }
  }

  void _reply(Message m) {
    
    _out.send(m.encode());
  }

  void _reject(String ref, String text) {
    
    _reply(Reject(ref: ref, text: text));
  }

  void _ack(Order o) {
    
    _reply(Ack(ref: o.ref, id: o.id, qty: o.qty, price: o.price));
  }

  void _open(Open m) {
    
    final limits = m.tier == 0x50 ? professional : retail; // P
    final added = _accounts.add(Account(m.account, m.owner, limits));
    if (!added) {
      _reject(m.account, 'account exists');
    }
  }

  /// Whether the account may have an order of this size and price; the member is told why not.
  bool _permit(Account a, String ref, int qty, int price) {
    
    final refusal = _accounts.check(a, qty, price);
    if (refusal != null) {
      _reject(ref, refusal.toString());
      return false;
    }
    return true;
  }

  /// Puts a permitted order on its book and counts it as open.
  void _place(Account a, Order o) {
    
    a.open += o.qty * o.price;
    _market.rest(o);
  }

  void _enter(NewOrder m) {
    
    final a = _accounts.find(m.account);
    if (a == null) {
      _reject(m.ref, 'unknown account ${m.account}');
      return;
    }
    if (_market.find(m.account, m.ref) != null) {
      _reject(m.ref, 'duplicate ${m.ref}');
      return;
    }
    if (!_permit(a, m.ref, m.qty, m.price)) {
      return;
    }
    _lastId++;
    final o = Order(
      id: _lastId,
      ref: m.ref,
      account: m.account,
      symbol: m.symbol,
      side: m.side,
      qty: m.qty,
      price: m.price,
      note: m.note,
    );
    final trades = _matcher.cross(o);
    _clear(trades);
    if (o.qty > 0) {
      _place(a, o);
    }
    _ack(o);
    _out.blot(o);
  }

  /// An order keeps its place in its queue when only its quantity goes down; any other change sends it to the back of the
  /// queue of its price.
  void _modify(Modify m) {
    
    final o = _market.find(m.account, m.ref);
    if (o == null) {
      _reject(m.ref, 'no order ${m.ref}');
      return;
    }
    final a = _accounts.find(m.account)!;
    if (m.price == o.price && m.qty > 0 && m.qty <= o.qty) {
      a.open -= (o.qty - m.qty) * o.price;
      o.qty = m.qty;
      _ack(o);
      return;
    }
    final held = o.qty * o.price;
    a.open -= held;
    final allowed = _permit(a, m.ref, m.qty, m.price);
    a.open += held;
    if (!allowed) {
      return;
    }
    _withdraw(a, o);
    final changed = Order(
      id: o.id,
      ref: o.ref,
      account: o.account,
      symbol: o.symbol,
      side: o.side,
      qty: m.qty,
      price: m.price,
      note: o.note,
      filled: o.filled,
    );
    _clear(_matcher.cross(changed));
    if (changed.qty > 0) {
      _place(a, changed);
    }
    _ack(changed);
  }

  void _withdraw(Account a, Order o) {
    
    _market.pull(o);
    a.open -= o.qty * o.price;
  }

  void _cancel(Cancel m) {
    
    final o = _market.find(m.account, m.ref);
    if (o == null) {
      _reject(m.ref, 'no order ${m.ref}');
      return;
    }
    final a = _accounts.find(m.account)!;
    _withdraw(a, o);
    _ack(o);
    _out.audit('cancel ${o.account} ${o.ref}');
  }

  void _cancelAll(CancelAll m) {
    
    final a = _accounts.find(m.account);
    if (a == null) {
      _reject('', 'unknown account ${m.account}');
      return;
    }
    for (final o in _market.of(m.account)) {
      _withdraw(a, o);
      _out.audit('mass cancel ${o.ref} ${o.note}');
    }
  }

  void _depth(Depth m) {
    
    final b = _market.book(m.symbol);
    for (final side in [buy, sell]) {
      for (final q in b.depth(side, m.levels)) {
        _reply(Level(side: side, price: q.price, qty: q.qty, orders: q.orders));
      }
    }
  }

  void _exposure(Exposure m) {
    
    final a = _accounts.find(m.account);
    if (a == null) {
      _reject('', 'unknown account ${m.account}');
      return;
    }
    _out.exposure('${a.owner} ${a.open}');
  }

  /// Does what follows from the trades: the maker has less open, both sides are told, the ledger is posted and the trade
  /// is printed.
  void _clear(List<Trade> trades) {
    
    for (final t in trades) {
      final maker = _accounts.find(t.maker.account);
      if (maker != null) {
        maker.open -= t.qty * t.price;
      }
      _fill(t.maker.ref, t.makerState, t.price, t.qty);
      _fill(t.taker.ref, t.takerState, t.price, t.qty);
      for (final entry in _ledger.record(t.buyer, t.seller, t.price, t.qty)) {
        _out.post(entry);
      }
      final line = _tape.add(t.symbol, t.price, t.qty);
      _out.printLine(line);
    }
  }

  void _fill(String ref, String state, int price, int qty) {
    
    _reply(Fill(ref: ref, state: state, price: price, qty: qty));
  }

  /// Writes the settlement file.
  void _closeDay(Close m) {
    
    for (final s in net(_ledger, _tape)) {
      _out.settle(s.line(m.day));
    }
  }
}
