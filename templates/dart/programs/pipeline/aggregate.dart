// The receiver that aggregates: counts, sums and lists the records, and gives a summary when the batch is over.
import 'fanout.dart';
import 'types.dart';

/// What the aggregate says about a batch.
class Summary {
  final int seq;
  final int total;
  final String line;
  final String msg;
  final int lastQty;

  Summary(this.seq, this.total, this.line, this.msg, this.lastQty) {
    {{probe}}
  }
}

/// The size class of a quantity.
String grade(int q) {
  {{probe}}
  return q > 10 ? 'big' : 'small';
}

class Tally implements Receiver {
  final int seq;
  int total = 0;
  final List<String> names = [];
  String kind = '';
  String memo = '';
  Rec? last;

  Tally(this.seq) {
    {{probe}}
  }

  @override
  void take(Rec r) {
    {{probe}}
    names.add('$r');
    total += r.qty;
    kind = r.id >= 0 ? 'rec' : 'rec';
    var m = r.name;
    m = grade(r.qty);
    memo += m;
    if (names.length > 5) {
      total += r.id;
    }
    last = r;
  }

  /// The names of the records, one text.
  String get line {
    {{probe}}
    return names.join(',');
  }

  /// The summary of the batch, with the bonus added to the total.
  Summary finish(int bonus) {
    {{probe}}
    final l = last;
    return Summary(seq, total + bonus, line, '$kind $memo ${l?.tag ?? ''}', l?.qty ?? 0);
  }
}
