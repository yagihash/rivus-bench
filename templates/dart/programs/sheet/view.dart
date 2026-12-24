// Renders parts of a sheet as text.
import 'book.dart';
import 'cell.dart';

/// Draws a range as lines of columns, with the column letters on top and the row numbers on the left.
String grid(Book book, Range area) {
  {{probe}}
  final out = StringBuffer();
  for (var col = area.from.col; col <= area.to.col; col++) {
    out.write('|${letters(col)}');
  }
  for (var row = area.from.row; row <= area.to.row; row++) {
    out.write('\n$row');
    for (var col = area.from.col; col <= area.to.col; col++) {
      out.write('|${book.{{layer "vat"}}at((col: col, row: row)).text}');
    }
  }
  return out.toString();
}

/// Writes the values of a range as comma separated lines.
String csv(Book book, Range area) {
  {{probe}}
  final lines = <String>[];
  for (var row = area.from.row; row <= area.to.row; row++) {
    final fields = <String>[];
    for (var col = area.from.col; col <= area.to.col; col++) {
      fields.add({{layer "vq"}}_quote(book.at((col: col, row: row)).text));
    }
    lines.add(fields.join(','));
  }
  return lines.join('\n');
}

String _quote(String field) {
  {{probe}}
  if (field.contains(',') || field.contains('"') || field.contains('\n')) {
    return '"${field.replaceAll('"', '""')}"';
  }
  return field;
}

/// The status line of one cell: its name, its value and, for a formula, the formula.
String statusLine(Book book, Ref at) {
  {{probe}}
  var line = '${at.name}: ${book.{{layer "vline"}}at(at).text}';
  final input = book.input(at);
  if (input.startsWith('=')) {
    line += ' ($input)';
  }
  return line;
}

/// Describes each change on a line of its own.
String history(List<Change> changes) {
  {{probe}}
  final out = StringBuffer();
  for (final c in changes) {
    out.write('${c.ref.name} [${c.before}] -> [${c.after}]\n');
  }
  return out.toString();
}
