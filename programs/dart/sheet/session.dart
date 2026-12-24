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
    
    try {
      book.set(name, input);
    } on Refused catch (e) {
      fail(e.message);
    }
  }

  void fail(String message) {
    
    conn.write(Frame(9, 0, message));
    sinkString('k-error', message);
  }

  void draw(Range area) {
    
    final page = view.grid(book, area);
    conn.write(Frame(1, 0, page));
    sinkString('k-grid', page);
  }

  void status(Ref at) {
    
    final line = view.statusLine(book, at);
    conn.write(Frame(2, 0, line));
    sinkString('k-status', line);
  }

  void export(String path, Range area) {
    
    final content = view.csv(book, area);
    fs.writeFile(path, content);
    sinkString('k-export', content);
  }

  void journal() {
    
    final content = view.history(book.changes);
    fs.append('changes.log', content);
    sinkString('k-log', content);
  }

  /// Stores one row for each cell of the area that shows something.
  void save(Range area) {
    
    for (final (i, r) in area.refs.indexed) {
      final shown = book.at(r).text;
      if (shown.isEmpty) {
        continue;
      }
      db.insert(Row(i, r.name, 0, shown));
      sinkString('k-row', '${r.name}=$shown');
    }
  }
}
