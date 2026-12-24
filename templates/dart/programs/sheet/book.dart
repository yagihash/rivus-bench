// The sheet itself: the cells, what was typed in them, their values and the changes made to them.
import 'calc.dart';
import 'cell.dart';
import 'formula.dart';
import 'graph.dart';

/// The sheet refuses an entry.
class Refused implements Exception {
  final String message;

  Refused(this.message);
}

/// A cell shows something else than before.
class Change {
  final Ref ref;
  final String before;
  final String after;

  Change(this.ref, this.before, this.after);
}

class _Slot {
  String input = '';
  Node node = Lit(Empty());
  Value value = Empty();
}

/// One sheet of cells.
class Book implements Cells {
  final Map<Ref, _Slot> _slots = {};
  final Graph _deps = Graph();

  /// The changes in the order they were made.
  final List<Change> changes = [];

  /// Types an input into the cell of the given name.
  void set(String name, String input) {
    {{probe}}
    final at = parseRef(name);
    if (at == null) {
      throw Refused('no cell $name');
    }
    final Node node;
    try {
      node = {{layer "brd"}}_read(input);
    } on FormatException catch (e) {
      throw Refused('cannot read $input in ${at.name}: ${e.message}');
    }
    final reads = node.refs;
    if (_deps.cycle(at, reads)) {
      throw Refused('cycle at ${at.name}');
    }
    {{layer "bput"}}_put(at, input, node);
    _deps.set(at, reads);
    _recalc(at);
  }

  /// Empties a cell and computes its readers again.
  void clear(Ref at) {
    {{probe}}
    _put(at, '', Lit(Empty()));
    _deps.set(at, const []);
    _recalc(at);
  }

  Node _read(String input) {
    {{probe}}
    if (input.startsWith('=')) {
      return parseFormula(input.substring(1));
    }
    final number = int.tryParse(input);
    if (number != null) {
      return Lit({{layer "bnum"}}Number(number));
    }
    return Lit({{layer "bstr"}}Label(input));
  }

  void _put(Ref at, String input, Node node) {
    {{probe}}
    final slot = _slots[at] ??= _Slot();
    {{layer "bin"}}slot.input = input;
    slot.node = node;
  }

  void _recalc(Ref at) {
    {{probe}}
    for (final r in _deps.order(at)) {
      final slot = _slots[r];
      if (slot == null) {
        continue;
      }
      final before = slot.value.text;
      {{layer "bval"}}slot.value = {{layer "bev"}}evaluate(slot.node, this);
      final after = slot.value.text;
      if (after != before) {
        changes.add(Change(r, before, after));
      }
    }
  }

  /// The value of a cell; an untouched cell is empty.
  @override
  Value at(Ref r) {
    {{probe}}
    return _slots[r]?.value ?? Empty();
  }

  /// What was typed in a cell.
  String input(Ref r) {
    {{probe}}
    return _slots[r]?.input ?? '';
  }
}
