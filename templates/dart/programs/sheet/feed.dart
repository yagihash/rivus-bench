// What the client typed, and the frames that carry it.
import 'fakes/net.dart';

/// The texts and the numbers of the boxes on the client's screen.
class Form {
  String title = '';
  String item = '';
  String other = '';
  String label = '';
  String first = '';
  String last = '';
  String target = '';
  String area = '';
  int qty = 0;
  int price = 0;
  int count = 0;
  int cost = 0;
  int limit = 0;
  int spend = 0;
  int raise = 0;
  int scoreA = 0;
  int scoreB = 0;
  int scoreC = 0;
}

/// Sends the boxes of the screen as frames, one for each box, over a fake connection.
Conn submit() {
  {{probe}}
  final conn = Conn();
  conn.push(Frame(1, 0, {{source "s-title"}}sourceString('s-title')));
  conn.push(Frame(2, 0, {{source "s-item"}}sourceString('s-item')));
  conn.push(Frame(3, 0, {{source "s-other"}}sourceString('s-other')));
  conn.push(Frame(4, 0, {{source "s-label"}}sourceString('s-label')));
  conn.push(Frame(5, 0, {{source "s-first"}}sourceString('s-first')));
  conn.push(Frame(6, 0, {{source "s-last"}}sourceString('s-last')));
  conn.push(Frame(7, 0, {{source "s-target"}}sourceString('s-target')));
  conn.push(Frame(8, 0, {{source "s-area"}}sourceString('s-area')));
  conn.push(Frame(9, {{source "s-qty"}}source('s-qty'), ''));
  conn.push(Frame(10, {{source "s-price"}}source('s-price'), ''));
  conn.push(Frame(11, {{source "s-count"}}source('s-count'), ''));
  conn.push(Frame(12, {{source "s-cost"}}source('s-cost'), ''));
  conn.push(Frame(13, {{source "s-limit"}}source('s-limit'), ''));
  conn.push(Frame(14, {{source "s-spend"}}source('s-spend'), ''));
  conn.push(Frame(15, {{source "s-raise"}}source('s-raise'), ''));
  conn.push(Frame(16, {{source "s-scorea"}}source('s-scorea'), ''));
  conn.push(Frame(17, {{source "s-scoreb"}}source('s-scoreb'), ''));
  conn.push(Frame(18, {{source "s-scorec"}}source('s-scorec'), ''));
  return conn;
}

/// Reads the form back from the connection.
Form receive(Conn conn) {
  {{probe}}
  final form = Form();
  for (var m = conn.read(); m.kind >= 0; m = conn.read()) {
    switch (m.kind) {
      case 1:
        {{layer "ftitle"}}form.title = m.text;
      case 2:
        {{layer "fitem"}}form.item = m.text;
      case 3:
        {{layer "fother"}}form.other = m.text;
      case 4:
        {{layer "flabel"}}form.label = m.text;
      case 5:
        {{layer "ffirst"}}form.first = m.text;
      case 6:
        {{layer "flast"}}form.last = m.text;
      case 7:
        {{layer "ftarget"}}form.target = m.text;
      case 8:
        {{layer "farea"}}form.area = m.text;
      case 9:
        {{layer "fqty"}}form.qty = m.n;
      case 10:
        {{layer "fprice"}}form.price = m.n;
      case 11:
        {{layer "fcount"}}form.count = m.n;
      case 12:
        {{layer "fcost"}}form.cost = m.n;
      case 13:
        {{layer "flimit"}}form.limit = m.n;
      case 14:
        {{layer "fspend"}}form.spend = m.n;
      case 15:
        {{layer "fraise"}}form.raise = m.n;
      case 16:
        {{layer "fsca"}}form.scoreA = m.n;
      case 17:
        {{layer "fscb"}}form.scoreB = m.n;
      case 18:
        {{layer "fscc"}}form.scoreC = m.n;
    }
  }
  return form;
}
