// What the client sent with a file, and the frames that carry it.
import 'fakes/net.dart';

/// The lines of an uploaded file, and the settings it was saved with.
class Upload {
  final List<String> lines = [];
  String heading = '';
  String column = '';
  String currency = '';
  String footer = '';
  String alias = '';
  String wanted = '';
  int rate = 0;
}

/// Sends the file and its settings as frames over a fake connection.
Conn attach() {
  {{probe}}
  final conn = Conn();
  conn.push(Frame(1, 0, {{source "s-line1"}}sourceString('s-line1')));
  conn.push(Frame(1, 0, {{source "s-line2"}}sourceString('s-line2')));
  conn.push(Frame(1, 0, {{source "s-line3"}}sourceString('s-line3')));
  conn.push(Frame(2, 0, {{source "s-heading"}}sourceString('s-heading')));
  conn.push(Frame(3, 0, {{source "s-column"}}sourceString('s-column')));
  conn.push(Frame(4, 0, {{source "s-currency"}}sourceString('s-currency')));
  conn.push(Frame(5, 0, {{source "s-footer"}}sourceString('s-footer')));
  conn.push(Frame(6, 0, {{source "s-alias"}}sourceString('s-alias')));
  conn.push(Frame(7, 0, {{source "s-wanted"}}sourceString('s-wanted')));
  conn.push(Frame(8, {{source "s-rate"}}source('s-rate'), ''));
  return conn;
}

/// Reads the file and its settings back from the connection.
Upload unpack(Conn conn) {
  {{probe}}
  final upload = Upload();
  for (var m = conn.read(); m.kind >= 0; m = conn.read()) {
    switch (m.kind) {
      case 1:
        {{layer "ulines"}}upload.lines.add(m.text);
      case 2:
        {{layer "uheading"}}upload.heading = m.text;
      case 3:
        {{layer "ucolumn"}}upload.column = m.text;
      case 4:
        {{layer "ucurrency"}}upload.currency = m.text;
      case 5:
        {{layer "ufooter"}}upload.footer = m.text;
      case 6:
        {{layer "ualias"}}upload.alias = m.text;
      case 7:
        {{layer "uwanted"}}upload.wanted = m.text;
      case 8:
        {{layer "urate"}}upload.rate = m.n;
    }
  }
  return upload;
}
