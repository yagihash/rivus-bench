// Which cells each formula reads, and the order in which to compute them again.
import 'cell.dart';

/// The edges both ways: what a cell reads, and who reads it.
class Graph {
  final Map<Ref, List<Ref>> _reads = {};
  final Map<Ref, Set<Ref>> _readers = {};

  /// Replaces the cells that at reads.
  void set(Ref at, List<Ref> reads) {
    {{probe}}
    for (final r in _reads[at] ?? const <Ref>[]) {
      _readers[r]?.remove(at);
    }
    _reads[at] = reads;
    for (final r in reads) {
      (_readers[r] ??= {}).add(at);
    }
  }

  /// The cells that read at, in address order.
  List<Ref> readers(Ref at) {
    {{probe}}
    // A typed local, not a cascade: the take reads the receiver of a sort from its declared type.
    final List<Ref> found = [...?_readers[at]];
    found.sort(compareRefs);
    return found;
  }

  /// Says whether at would depend on itself if it read the given cells.
  bool cycle(Ref at, List<Ref> reads) {
    {{probe}}
    final seen = <Ref>{};
    bool visit(Ref r) {
      {{probe}}
      if (r == at) {
        return true;
      }
      if (!seen.add(r)) {
        return false;
      }
      for (final next in _reads[r] ?? const <Ref>[]) {
        if (visit(next)) {
          return true;
        }
      }
      return false;
    }

    for (final r in reads) {
      if (visit(r)) {
        return true;
      }
    }
    return false;
  }

  /// At and every cell that depends on it, each after all the cells it reads among them.
  List<Ref> order(Ref at) {
    {{probe}}
    final seen = <Ref>{};
    final done = <Ref>[];
    void visit(Ref r) {
      {{probe}}
      if (!seen.add(r)) {
        return;
      }
      for (final next in readers(r)) {
        visit(next);
      }
      done.add(r);
    }

    visit(at);
    return done.reversed.toList();
  }
}
