// The gateway takes the byte stream of the members, checks each request and keeps the books.
import 'dart:typed_data';

import 'account.dart';
import 'book.dart';
import 'frame.dart';
import 'market.dart';
import 'message.dart';
import 'reply.dart';

/// What the gateway writes: replies to the members, the blotter of accepted orders, the audit trail and the exposure report.
abstract interface class Out {
  void send(Uint8List frame);
  void blot(Order o);
  void audit(String line);
  void exposure(String line);
}

/// One session of the order gateway.
class Gateway {
  final Reframer _stream = Reframer();
  final Registry _accounts = Registry();
  final Market _market = Market();
  final Out _out;
  late final Map<int, bool Function(Uint8List)> _routes;
  int _lastId = 0;

  Gateway(this._out) {
    {{probe}}
    _routes = {
      tOpen: (body) {
        {{probe}}
        final m = {{layer "dop"}}parseOpen(body);
        if (m != null) {
          {{layer "hop"}}_open(m);
        }
        return m != null;
      },
      tNew: (body) {
        {{probe}}
        final m = {{layer "dnw"}}parseNew(body);
        if (m != null) {
          {{layer "hnw"}}_enter(m);
        }
        return m != null;
      },
      tModify: (body) {
        {{probe}}
        final m = {{layer "dmd"}}parseModify(body);
        if (m != null) {
          {{layer "hmd"}}_modify(m);
        }
        return m != null;
      },
      tCancel: (body) {
        {{probe}}
        final m = {{layer "dcn"}}parseCancel(body);
        if (m != null) {
          {{layer "hcn"}}_cancel(m);
        }
        return m != null;
      },
      tCancelAll: (body) {
        {{probe}}
        final m = parseCancelAll(body);
        if (m != null) {
          _cancelAll(m);
        }
        return m != null;
      },
      tDepth: (body) {
        {{probe}}
        final m = parseDepth(body);
        if (m != null) {
          _depth(m);
        }
        return m != null;
      },
      tExposure: (body) {
        {{probe}}
        final m = parseExposure(body);
        if (m != null) {
          _exposure(m);
        }
        return m != null;
      },
    };
  }

  /// Takes the next chunk of the stream and serves the requests that are whole now.
  void receive(List<int> chunk) {
    {{probe}}
    for (final f in _stream.{{layer "feed"}}feed(chunk)) {
      final route = _routes[f.type];
      if (route == null || !route{{layer "rte"}}(f.body)) {
        _reject('', 'bad frame');
      }
    }
  }

  void _reply(Message m) {
    {{probe}}
    _out.{{layer "snd"}}send(m.{{layer "renc"}}encode());
  }

  void _reject(String ref, String text) {
    {{probe}}
    {{layer "rrp"}}_reply(Reject(ref: ref, text: text));
  }

  void _ack(Order o) {
    {{probe}}
    {{layer "arp"}}_reply(Ack(ref: o.ref, id: o.id, qty: o.qty, price: o.price));
  }

  void _open(Open m) {
    {{probe}}
    final limits = m.tier == 0x50 ? professional : retail; // P
    final added = _accounts.{{layer "radd"}}add(Account(m.account, m.owner, limits));
    if (!added) {
      _reject(m.account, 'account exists');
    }
  }

  /// Whether the account may have an order of this size and price; the member is told why not.
  bool _permit(Account a, String ref, int qty, int price) {
    {{probe}}
    final refusal = _accounts.{{layer "chk"}}check(a, qty, price);
    if (refusal != null) {
      {{layer "rjc"}}_reject(ref, refusal.{{layer "etx"}}toString());
      return false;
    }
    return true;
  }

  /// Puts a permitted order on its book and counts it as open.
  void _place(Account a, Order o) {
    {{probe}}
    a.open += o.qty * o.price;
    _market.{{layer "rest"}}rest(o);
  }

  void _enter(NewOrder m) {
    {{probe}}
    final a = _accounts.find(m.account);
    if (a == null) {
      {{layer "unk"}}_reject(m.ref, 'unknown account ${m.account}');
      return;
    }
    if (_market.find(m.account, m.ref) != null) {
      _reject(m.ref, 'duplicate ${m.ref}');
      return;
    }
    if (!{{layer "adm"}}_permit(a, m.ref, m.qty, m.price)) {
      return;
    }
    _lastId++;
    {{layer "mko"}}final o = Order(
      id: _lastId,
      ref: m.ref,
      account: m.account,
      symbol: m.symbol,
      side: m.side,
      qty: m.qty,
      price: m.price,
      note: m.note,
    );
    {{layer "plc"}}_place(a, o);
    {{layer "ackn"}}_ack(o);
    _out.{{layer "blt"}}blot(o);
  }

  /// An order keeps its place in its queue when only its quantity goes down; any other change sends it to the back of the
  /// queue of its price.
  void _modify(Modify m) {
    {{probe}}
    final o = _market.find(m.account, m.ref);
    if (o == null) {
      _reject(m.ref, 'no order ${m.ref}');
      return;
    }
    final a = _accounts.find(m.account)!;
    if (m.price == o.price && m.qty > 0 && m.qty <= o.qty) {
      a.open -= (o.qty - m.qty) * o.price;
      {{layer "shr"}}o.qty = m.qty;
      {{layer "ackm"}}_ack(o);
      return;
    }
    final held = o.qty * o.price;
    a.open -= held;
    final allowed = {{layer "radm"}}_permit(a, m.ref, m.qty, m.price);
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
    );
    _place(a, changed);
    _ack(changed);
  }

  void _withdraw(Account a, Order o) {
    {{probe}}
    _market.pull(o);
    a.open -= o.qty * o.price;
  }

  void _cancel(Cancel m) {
    {{probe}}
    final o = _market.find(m.account, m.ref);
    if (o == null) {
      {{layer "noc"}}_reject(m.ref, 'no order ${m.ref}');
      return;
    }
    final a = _accounts.find(m.account)!;
    _withdraw(a, o);
    _ack(o);
    _out.{{layer "aud"}}audit('cancel ${o.account} ${o.ref}');
  }

  void _cancelAll(CancelAll m) {
    {{probe}}
    final a = _accounts.find(m.account);
    if (a == null) {
      _reject('', 'unknown account ${m.account}');
      return;
    }
    for (final o in _market.{{layer "mine"}}of(m.account)) {
      _withdraw(a, o);
      _out.{{layer "audm"}}audit('mass cancel ${o.ref} ${o.note}');
    }
  }

  void _depth(Depth m) {
    {{probe}}
    final b = _market.book(m.symbol);
    for (final side in [buy, sell]) {
      for (final q in b.{{layer "dpt"}}depth(side, m.levels)) {
        {{layer "lrp"}}_reply(Level(side: side, price: q.price, qty: q.qty, orders: q.orders));
      }
    }
  }

  void _exposure(Exposure m) {
    {{probe}}
    final a = _accounts.find(m.account);
    if (a == null) {
      _reject('', 'unknown account ${m.account}');
      return;
    }
    _out.{{layer "exp"}}exposure('${a.owner} ${a.open}');
  }
}
