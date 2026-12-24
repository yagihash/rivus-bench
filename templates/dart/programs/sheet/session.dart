// One user's work on a sheet: the sheet, the screen it is drawn on, the files and the database.
import 'book.dart';
import 'cell.dart';
import 'fakes/db.dart';
import 'fakes/fs.dart';
import 'fakes/net.dart';
import 'view.dart' as view;

/// The session of a user.
class Session {
  final Book book = Book();
  final Conn conn = Conn();
  final FS fs = FS();
  final DB db = DB();

  /// Types into a cell and shows the reason when the sheet refuses it.
  void enter(String name, String input) {
    {{probe}}
    try {
      book.{{layer "sset"}}set(name, input);
    } on Refused catch (e) {
      {{layer "serr"}}fail(e.message);
    }
  }

  void fail(String message) {
    {{probe}}
    conn.write(Frame(9, 0, message));
    {{sink "k-error"}}sinkString('k-error', message);
  }

  void draw(Range area) {
    {{probe}}
    final page = view.{{layer "sgrid"}}grid(book, area);
    conn.write(Frame(1, 0, page));
    {{sink "k-grid"}}sinkString('k-grid', page);
  }

  void status(Ref at) {
    {{probe}}
    final line = view.{{layer "sline"}}statusLine(book, at);
    conn.write(Frame(2, 0, line));
    {{sink "k-status"}}sinkString('k-status', line);
  }

  void export(String path, Range area) {
    {{probe}}
    final content = view.{{layer "scsv"}}csv(book, area);
    fs.writeFile(path, content);
    {{sink "k-export"}}sinkString('k-export', content);
  }

  void journal() {
    {{probe}}
    final content = view.{{layer "shist"}}history(book.changes);
    fs.append('changes.log', content);
    {{sink "k-log"}}sinkString('k-log', content);
  }

  /// Stores one row for each cell of the area that shows something.
  void save(Range area) {
    {{probe}}
    for (final (i, r) in area.refs.indexed) {
      final shown = book.{{layer "sat"}}at(r).text;
      if (shown.isEmpty) {
        continue;
      }
      db.insert(Row(i, r.name, 0, shown));
      {{sink "k-row"}}sinkString('k-row', '${r.name}=$shown');
    }
  }
}
