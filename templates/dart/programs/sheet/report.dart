// Lays out a part of a sheet as a page with a heading, and adds up its amounts.
import 'book.dart';
import 'cell.dart';
import 'format.dart';

/// What surrounds the cells of a page.
class Layout {
  final String heading;
  final List<String> columns;
  final String footer;

  Layout({required this.heading, required this.columns, required this.footer});
}

/// Shows the heading, the column titles, a line for each row of the range and the footer.
String page(Book book, Range area, Layout layout, Styles styles) {
  {{probe}}
  final lines = [layout.heading, layout.columns.join(' | ')];
  for (var row = area.from.row; row <= area.to.row; row++) {
    final fields = <String>[];
    for (var col = area.from.col; col <= area.to.col; col++) {
      fields.add(styles.{{layer "pshow"}}show(col, book.at((col: col, row: row))));
    }
    lines.add(fields.join(' | '));
  }
  if (layout.footer.isNotEmpty) {
    lines.add(layout.footer);
  }
  return lines.join('\n');
}

/// Adds up the numbers of the range.
int sum(Book book, Range area) {
  {{probe}}
  var total = 0;
  for (final r in area.refs) {
    final value = book.{{layer "rat"}}at(r);
    if (value is Number) {
      total += value.number;
    }
  }
  return total;
}
