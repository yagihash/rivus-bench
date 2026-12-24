// The address of a cell, the range of cells and the value of a cell.

/// The address of a cell: column and row, both from 1.
typedef Ref = ({int col, int row});

const _letterA = 65;
const _letterZ = 90;

/// Reads an address such as B3: capital letters, then digits.
Ref? parseRef(String text) {
  {{probe}}
  var col = 0;
  var i = 0;
  while (i < text.length && text.codeUnitAt(i) >= _letterA && text.codeUnitAt(i) <= _letterZ) {
    col = col * 26 + text.codeUnitAt(i) - _letterA + 1;
    i++;
  }
  if (i == 0 || i > 2) {
    return null;
  }
  final row = int.tryParse(text.substring(i));
  if (row == null || row < 1) {
    return null;
  }
  return (col: col, row: row);
}

/// The name of a column.
String letters(int col) {
  {{probe}}
  var name = '';
  var rest = col;
  while (rest > 0) {
    rest--;
    name = String.fromCharCode(_letterA + rest % 26) + name;
    rest ~/= 26;
  }
  return name;
}

/// Orders addresses by row, then by column.
int compareRefs(Ref a, Ref b) {
  {{probe}}
  return a.row != b.row ? a.row - b.row : a.col - b.col;
}

extension RefName on Ref {
  /// The address as it is written.
  String get name => '${letters(col)}$row';
}

/// The rectangle of cells between two corners.
class Range {
  final Ref from;
  final Ref to;

  Range(this.from, this.to);

  /// The addresses of the range, row by row.
  List<Ref> get refs => [
        for (var row = from.row; row <= to.row; row++)
          for (var col = from.col; col <= to.col; col++) (col: col, row: row),
      ];
}

/// What a cell shows: a number, a text, an error or nothing.
sealed class Value {
  /// The value as it is shown.
  String get text => switch (this) {
        Number(:final number) => '$number',
        Label(:final label) => label,
        Failure(:final message) => '#$message',
        Empty() => '',
      };
}

class Empty extends Value {}

class Number extends Value {
  final int number;

  Number(this.number) {
    {{probe}}
  }
}

class Label extends Value {
  final String label;

  Label(this.label) {
    {{probe}}
  }
}

class Failure extends Value {
  final String message;

  Failure(this.message);
}
