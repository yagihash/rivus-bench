// Reads the lines of a comma separated file into a sheet.
import 'cell.dart';

/// Cuts a line into its fields. A field in double quotes may hold commas, and a doubled quote stands for one.
List<String> split(String line) {
  {{probe}}
  final fields = <String>[];
  final field = StringBuffer();
  var quoted = false;
  for (var i = 0; i < line.length; i++) {
    final c = line[i];
    if (quoted && c == '"' && i + 1 < line.length && line[i + 1] == '"') {
      field.write('"');
      i++;
    } else if (c == '"') {
      quoted = !quoted;
    } else if (c == ',' && !quoted) {
      fields.add(field.toString());
      field.clear();
    } else {
      field.write(c);
    }
  }
  if (quoted) {
    throw FormatException('open quote in $line');
  }
  fields.add(field.toString());
  return fields;
}

/// Puts the fields of each line into a row of its own, from the cell at, and hands a line that cannot be read to reject.
void load(List<String> lines, Ref at, void Function(String name, String input) put, void Function(String text) reject) {
  {{probe}}
  for (final (row, line) in lines.indexed) {
    final List<String> fields;
    try {
      fields = {{layer "lsplit"}}split(line);
    } on FormatException catch (e) {
      reject(e.message);
      continue;
    }
    for (final (col, field) in fields.indexed) {
      put{{layer "lput"}}((col: at.col + col, row: at.row + row).name, field);
    }
  }
}
