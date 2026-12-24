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
  
  final conn = Conn();
  conn.push(Frame(1, 0, sourceString('s-title')));
  conn.push(Frame(2, 0, sourceString('s-item')));
  conn.push(Frame(3, 0, sourceString('s-other')));
  conn.push(Frame(4, 0, sourceString('s-label')));
  conn.push(Frame(5, 0, sourceString('s-first')));
  conn.push(Frame(6, 0, sourceString('s-last')));
  conn.push(Frame(7, 0, sourceString('s-target')));
  conn.push(Frame(8, 0, sourceString('s-area')));
  conn.push(Frame(9, source('s-qty'), ''));
  conn.push(Frame(10, source('s-price'), ''));
  conn.push(Frame(11, source('s-count'), ''));
  conn.push(Frame(12, source('s-cost'), ''));
  conn.push(Frame(13, source('s-limit'), ''));
  conn.push(Frame(14, source('s-spend'), ''));
  conn.push(Frame(15, source('s-raise'), ''));
  conn.push(Frame(16, source('s-scorea'), ''));
  conn.push(Frame(17, source('s-scoreb'), ''));
  conn.push(Frame(18, source('s-scorec'), ''));
  return conn;
}

/// Reads the form back from the connection.
Form receive(Conn conn) {
  
  final form = Form();
  for (var m = conn.read(); m.kind >= 0; m = conn.read()) {
    switch (m.kind) {
      case 1:
        form.title = m.text;
      case 2:
        form.item = m.text;
      case 3:
        form.other = m.text;
      case 4:
        form.label = m.text;
      case 5:
        form.first = m.text;
      case 6:
        form.last = m.text;
      case 7:
        form.target = m.text;
      case 8:
        form.area = m.text;
      case 9:
        form.qty = m.n;
      case 10:
        form.price = m.n;
      case 11:
        form.count = m.n;
      case 12:
        form.cost = m.n;
      case 13:
        form.limit = m.n;
      case 14:
        form.spend = m.n;
      case 15:
        form.raise = m.n;
      case 16:
        form.scoreA = m.n;
      case 17:
        form.scoreB = m.n;
      case 18:
        form.scoreC = m.n;
    }
  }
  return form;
}
