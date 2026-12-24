// A session with the tools of the longer jobs: undo, range names and number formats.
import 'book.dart';
import 'cell.dart';
import 'fakes/db.dart';
import 'fakes/net.dart';
import 'format.dart';
import 'history.dart';
import 'names.dart';
import 'report.dart' as report;
import 'session.dart';

/// The session of a user who takes entries back, names ranges and styles columns.
class Desk extends Session {
  late final History past = History(book);
  final Names names = Names();
  final Styles styles = Styles();

  /// Types into a cell so that the entry can be taken back.
  void write(String name, String input) {
    {{probe}}
    try {
      past.{{layer "dwrite"}}enter(name, input);
    } on Refused catch (e) {
      {{layer "dfail"}}fail(e.message);
    }
  }

  void undo() {
    {{probe}}
    try {
      past.undo();
    } on Refused catch (e) {
      fail(e.message);
    }
  }

  void redo() {
    {{probe}}
    try {
      past.redo();
    } on Refused catch (e) {
      fail(e.message);
    }
  }

  /// Saves the list of the entries that can be taken back.
  void pending() {
    {{probe}}
    final content = past.{{layer "dpast"}}describe();
    fs.writeFile('undo.log', content);
    {{sink "k-undo"}}sinkString('k-undo', content);
  }

  /// Writes into a cell the sum of a named range.
  void sum(String at, String name) {
    {{probe}}
    final formula = names.formula('SUM', name);
    if (formula == null) {
      {{layer "dmissing"}}fail('no range named $name');
      return;
    }
    write(at, formula);
  }

  void listNames() {
    {{probe}}
    final content = names.{{layer "dlist"}}list();
    conn.write(Frame(3, 0, content));
    {{sink "k-names"}}sinkString('k-names', content);
  }

  void page(Range area, report.Layout layout) {
    {{probe}}
    final content = report.{{layer "dpage"}}page(book, area, layout, styles);
    conn.write(Frame(4, 0, content));
    {{sink "k-page"}}sinkString('k-page', content);
  }

  /// Saves the sum of the range as one row.
  void total(Range area) {
    {{probe}}
    final amount = report.{{layer "dtotal"}}sum(book, area);
    db.insert(Row(1, 'total', amount, ''));
    {{sink "k-total"}}sinkString('k-total', 'total=$amount');
  }
}
