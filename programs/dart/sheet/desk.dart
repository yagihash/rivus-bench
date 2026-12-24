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
    
    try {
      past.enter(name, input);
    } on Refused catch (e) {
      fail(e.message);
    }
  }

  void undo() {
    
    try {
      past.undo();
    } on Refused catch (e) {
      fail(e.message);
    }
  }

  void redo() {
    
    try {
      past.redo();
    } on Refused catch (e) {
      fail(e.message);
    }
  }

  /// Saves the list of the entries that can be taken back.
  void pending() {
    
    final content = past.describe();
    fs.writeFile('undo.log', content);
    sinkString('k-undo', content);
  }

  /// Writes into a cell the sum of a named range.
  void sum(String at, String name) {
    
    final formula = names.formula('SUM', name);
    if (formula == null) {
      fail('no range named $name');
      return;
    }
    write(at, formula);
  }

  void listNames() {
    
    final content = names.list();
    conn.write(Frame(3, 0, content));
    sinkString('k-names', content);
  }

  void page(Range area, report.Layout layout) {
    
    final content = report.page(book, area, layout, styles);
    conn.write(Frame(4, 0, content));
    sinkString('k-page', content);
  }

  /// Saves the sum of the range as one row.
  void total(Range area) {
    
    final amount = report.sum(book, area);
    db.insert(Row(1, 'total', amount, ''));
    sinkString('k-total', 'total=$amount');
  }
}
