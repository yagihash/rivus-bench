// A spreadsheet that recalculates: each scenario is one user's work on a sheet.
import 'cell.dart';
import 'feed.dart';
import 'session.dart';

Range _area(String from, String to) {
  
  return Range(parseRef(from)!, parseRef(to)!);
}

Ref _cell(String name) {
  
  return parseRef(name)!;
}

/// Fills an order sheet with two lines and their totals, draws it and saves the totals.
void order() {
  
  final s = Session();
  final f = receive(submit());
  s.enter('A1', f.title);
  s.enter('A2', 'item');
  s.enter('B2', 'qty');
  s.enter('C2', 'price');
  s.enter('D2', 'total');
  s.enter('A3', f.item);
  s.enter('B3', '${f.qty}');
  s.enter('C3', '${f.price}');
  s.enter('D3', '=B3*C3');
  s.enter('A4', f.other);
  s.enter('B4', '${f.count}');
  s.enter('C4', '25');
  s.enter('D4', '=B4*C4');
  s.enter('D5', '=SUM(D3:D4)');
  s.draw(_area('A1', 'D4'));
  s.save(_area('D3', 'D5'));
}

/// Compares what was spent with a limit, then raises the spending and keeps the change log.
void budget() {
  
  final s = Session();
  final f = receive(submit());
  s.enter('A1', f.label);
  s.enter('B1', '${f.limit}');
  s.enter('B2', '${f.spend}');
  s.enter('B3', '=IF(B2>B1,"over","ok")');
  s.enter('B4', '=B1-B2');
  s.status(_cell('B3'));
  s.enter('B2', '${f.raise}');
  s.status(_cell('B4'));
  s.journal();
}

/// Types into a cell that the user names, asks for the sum of an area that the user writes, and tries two cells that read
/// each other.
void mistakes() {
  
  final s = Session();
  final f = receive(submit());
  s.enter(f.target, '1');
  s.enter('A1', '=SUM(${f.area})');
  s.enter('B1', '${f.cost}');
  s.enter('C1', '=B1*2');
  s.enter('B1', '=C1+1');
  s.enter('D1', '=NOPE(B1)');
  s.draw(_area('A1', 'D1'));
}

/// Joins the two parts of a name, and writes the tag it makes to a file.
void badge() {
  
  final s = Session();
  final f = receive(submit());
  s.enter('A1', f.first);
  s.enter('B1', f.last);
  s.enter('C1', '=UPPER(B1)&", "&A1');
  s.enter('D1', '=LEN(C1)');
  s.enter('A2', 'visitor');
  s.export('badge.csv', _area('C1', 'D1'));
  s.status(_cell('A2'));
}

/// Sums up three scores, then withdraws the last one.
void scores() {
  
  final s = Session();
  final f = receive(submit());
  s.enter('A1', '${f.scoreA}');
  s.enter('A2', '${f.scoreB}');
  s.enter('A3', '${f.scoreC}');
  s.enter('B1', '=MIN(A1:A3)');
  s.enter('B2', '=MAX(A1:A2)');
  s.enter('B3', '=AVG(A1:A3)');
  s.enter('C1', '=COUNT(A1:A3)');
  s.export('scores.csv', _area('B1', 'C3'));
  s.book.clear(_cell('A3'));
  s.status(_cell('B1'));
  s.status(_cell('C1'));
}
