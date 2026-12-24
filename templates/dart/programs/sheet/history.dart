// What was typed into a sheet, so that an entry can be taken back and made again.
import 'book.dart';
import 'cell.dart';

class _Edit {
  final Ref at;
  final String before;
  final String after;

  _Edit(this.at, this.before, this.after);
}

/// A sheet with a stack of the entries made and a stack of the entries taken back.
class History {
  final Book book;
  final List<_Edit> _done = [];
  final List<_Edit> _undone = [];

  History(this.book);

  /// Types into a cell and remembers what was there. A new entry drops the entries that were taken back.
  void enter(String name, String input) {
    {{probe}}
    final at = parseRef(name);
    if (at == null) {
      throw Refused('no cell $name');
    }
    final before = book.{{layer "hin"}}input(at);
    book.{{layer "hset"}}set(name, input);
    {{layer "hpush"}}_done.add(_Edit(at, before, input));
    _undone.clear();
  }

  /// Takes back the last entry.
  void undo() {
    {{probe}}
    if (_done.isEmpty) {
      return;
    }
    final edit = _done.removeLast();
    _undone.add(edit);
    {{layer "hback"}}_restore(edit.at, edit.before);
  }

  /// Makes again the last entry that was taken back.
  void redo() {
    {{probe}}
    if (_undone.isEmpty) {
      return;
    }
    final edit = _undone.removeLast();
    _done.add(edit);
    _restore(edit.at, edit.after);
  }

  void _restore(Ref at, String input) {
    {{probe}}
    if (input.isEmpty) {
      book.clear(at);
    } else {
      book.{{layer "hput"}}set(at.name, input);
    }
  }

  /// Lists the entries that can be taken back, the oldest first.
  String describe() {
    {{probe}}
    return [
      for (final e in _done) '${e.at.name}: [${e.before}] -> [${e.after}]',
    ].join('\n');
  }
}
